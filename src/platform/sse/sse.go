// Package sse là khung hub Server-Sent Events (một chiều) fan-out tới nhiều thuê bao.
// Đợt 1 ở mức khung trong tiến trình; fan-out đa tiến trình qua PostgreSQL
// LISTEN/NOTIFY (ADR-005) để lại slice sau. Lọc phạm vi nhìn thấy TRƯỚC khi đẩy
// là trách nhiệm của bên gọi Phat (BR-06).
package sse

import "sync"

// SuKien là một sự kiện đẩy tới client.
type SuKien struct {
	Ten  string // event: binh-luan | thong-bao
	ID   string // id: cursor để client nối lại (Last-Event-ID)
	Data []byte // data: JSON
}

// Hub quản lý các thuê bao theo kênh.
type Hub struct {
	mu      sync.RWMutex
	thueBao map[string]map[int]chan SuKien
	seq     int
}

// HubMoi tạo hub rỗng.
func HubMoi() *Hub {
	return &Hub{thueBao: make(map[string]map[int]chan SuKien)}
}

// DangKy đăng ký nhận sự kiện trên kênh; trả kênh nhận và hàm huỷ đăng ký.
func (h *Hub) DangKy(kenh string) (<-chan SuKien, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	id := h.seq
	ch := make(chan SuKien, 16)
	if h.thueBao[kenh] == nil {
		h.thueBao[kenh] = make(map[int]chan SuKien)
	}
	h.thueBao[kenh][id] = ch
	huy := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if m := h.thueBao[kenh]; m != nil {
			if c, ok := m[id]; ok {
				close(c)
				delete(m, id)
			}
		}
	}
	return ch, huy
}

// DangKyNhieu đăng ký nhận sự kiện trên NHIỀU kênh cùng lúc (fan-in về một kênh nhận) và
// trả hàm huỷ gộp. Dùng cho lọc phạm vi nhìn thấy theo kênh (ALL/INTERNAL/per-user): phiên
// chỉ đăng ký các kênh mình đủ điều kiện nên không bao giờ nhận sự kiện ngoài phạm vi (BR-06).
func (h *Hub) DangKyNhieu(kenhs ...string) (<-chan SuKien, func()) {
	out := make(chan SuKien, 16)
	var huys []func()
	done := make(chan struct{})
	for _, k := range kenhs {
		ch, huy := h.DangKy(k)
		huys = append(huys, huy)
		go func(ch <-chan SuKien) {
			for {
				select {
				case <-done:
					return
				case sk, mo := <-ch:
					if !mo {
						return
					}
					select {
					case out <- sk:
					case <-done:
						return
					default:
					}
				}
			}
		}(ch)
	}
	var motLan sync.Once
	huy := func() {
		motLan.Do(func() {
			close(done)
			for _, h := range huys {
				h()
			}
		})
	}
	return out, huy
}

// Phat đẩy sự kiện tới mọi thuê bao của kênh (không chặn: bỏ qua thuê bao đầy).
func (h *Hub) Phat(kenh string, sk SuKien) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.thueBao[kenh] {
		select {
		case ch <- sk:
		default:
		}
	}
}
