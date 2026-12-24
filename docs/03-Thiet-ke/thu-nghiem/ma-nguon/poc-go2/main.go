package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	pf "github.com/pdfcpu/pdfcpu/pkg/font"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

//go:embed f/DejaVuSans.ttf
var font []byte

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func dongDau() {
	dir, _ := os.MkdirTemp("", "f")
	must(api.EnsureDefaultConfigAt(dir))
	must(os.WriteFile(dir+"/DejaVuSans.ttf", font, 0600))
	must(api.InstallFonts(context.Background(), []string{dir + "/DejaVuSans.ttf"}))
	must(pf.LoadUserFonts(context.Background()))
	goc, err := os.ReadFile("/tmp/goc.pdf")
	must(err)
	wm, err := api.TextWatermark(context.Background(), "ĐÃ PHÁT HÀNH PH-0001", "font:DejaVuSans, points:14, pos:tr, off:-20 -20, scale:1 abs, rot:0, fillc:#C00000", true, false, types.POINTS, model.NewDefaultConfiguration())
	must(err)
	var out bytes.Buffer
	must(api.AddWatermarks(context.Background(), bytes.NewReader(goc), &out, nil, wm, model.NewDefaultConfiguration()))
	must(os.WriteFile("/tmp/dau.pdf", out.Bytes(), 0600))
	fmt.Println("dong dau OK", out.Len())
}

func khoTep() {
	c := s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String("http://127.0.0.1:8333"), UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider("k", "s", "")})
	ctx := context.Background()
	c.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("edms")})
	const n = int64(2) << 30
	h := sha256.New()
	blk := make([]byte, 1<<20)
	rand.Read(blk)
	r := io.TeeReader(io.LimitReader(&lap{blk, 0}, n), h)
	t := time.Now()
	_, err := manager.NewUploader(c, func(u *manager.Uploader) { u.PartSize = 10 << 20; u.Concurrency = 4 }).Upload(ctx, &s3.PutObjectInput{Bucket: aws.String("edms"), Key: aws.String("lon"), Body: r})
	must(err)
	fmt.Println("tai len 2GB", time.Since(t).Round(time.Millisecond))
	o, err := c.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("edms"), Key: aws.String("lon")})
	must(err)
	g := sha256.New()
	m, err := io.Copy(g, o.Body)
	must(err)
	fmt.Println("doc lai", m, "ma bam khop:", bytes.Equal(g.Sum(nil), h.Sum(nil)))
	o, err = c.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("edms"), Key: aws.String("lon"), Range: aws.String("bytes=1048576-1048585")})
	must(err)
	b, _ := io.ReadAll(o.Body)
	fmt.Println("doc theo khoang:", bytes.Equal(b, blk[:10]))
}

type lap struct {
	b []byte
	i int
}

func (l *lap) Read(p []byte) (int, error) {
	n := copy(p, l.b[l.i:])
	l.i = (l.i + n) % len(l.b)
	return n, nil
}

func tucThoi() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("POC_DB"))
	must(err)
	var mu sync.Mutex
	khach := map[chan string]bool{}
	go func() {
		c, err := db.Acquire(ctx)
		must(err)
		c.Exec(ctx, "listen poc")
		for {
			n, err := c.Conn().WaitForNotification(ctx)
			must(err)
			mu.Lock()
			for k := range khach {
				k <- n.Payload
			}
			mu.Unlock()
		}
	}()
	http.HandleFunc("GET /sse", func(w http.ResponseWriter, r *http.Request) {
		k := make(chan string, 64)
		mu.Lock()
		khach[k] = true
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		for m := range k {
			fmt.Fprintf(w, "data: %s\n\n", m)
			w.(http.Flusher).Flush()
		}
	})
	go func() { must(http.ListenAndServe("127.0.0.1:9177", nil)) }()
	time.Sleep(300 * time.Millisecond)
	var tre []time.Duration
	var wg sync.WaitGroup
	const phien, bl = 100, 50
	wg.Add(phien * bl)
	for i := 0; i < phien; i++ {
		go func() {
			r, err := http.Get("http://127.0.0.1:9177/sse")
			must(err)
			buf := make([]byte, 4096)
			for {
				n, err := r.Body.Read(buf)
				if err != nil {
					return
				}
				for _, l := range strings.Split(string(buf[:n]), "\n") {
					if s, ok := strings.CutPrefix(l, "data: "); ok {
						t0, _ := time.Parse(time.RFC3339Nano, s)
						mu.Lock()
						tre = append(tre, time.Since(t0))
						mu.Unlock()
						wg.Done()
					}
				}
			}
		}()
	}
	time.Sleep(time.Second)
	for i := 0; i < bl; i++ {
		_, err := db.Exec(ctx, "select pg_notify('poc',$1)", time.Now().Format(time.RFC3339Nano))
		must(err)
		time.Sleep(20 * time.Millisecond)
	}
	wg.Wait()
	sort.Slice(tre, func(a, b int) bool { return tre[a] < tre[b] })
	fmt.Println("su kien nhan", len(tre), "p95", tre[len(tre)*95/100], "lon nhat", tre[len(tre)-1])
}

func main() {
	switch os.Args[1] {
	case "dau":
		dongDau()
	case "s3":
		khoTep()
	case "sse":
		tucThoi()
	}
}
