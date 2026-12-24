package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/shared/errs"
)

// limitOffset nối LIMIT/OFFSET tham số hoá, bắt đầu từ $(soArg+1).
func limitOffset(soArg, limit, offset int) string {
	if limit <= 0 {
		return ""
	}
	// Giá trị số nguyên do máy chủ tính (paging), nội suy an toàn.
	return fmt.Sprintf(" limit %d offset %d", limit, offset)
}

// dichPlaceholder tăng mọi $N trong sql thêm offset (ghép mảnh phạm vi sau tham số khác).
// Chỉ xử lý chuỗi do hệ thống sinh ($ theo sau là chữ số) → an toàn.
func dichPlaceholder(sql string, offset int) string {
	if offset == 0 {
		return sql
	}
	var b strings.Builder
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if c != '$' {
			b.WriteByte(c)
			continue
		}
		j := i + 1
		for j < len(sql) && sql[j] >= '0' && sql[j] <= '9' {
			j++
		}
		if j == i+1 {
			b.WriteByte(c)
			continue
		}
		var n int
		fmt.Sscanf(sql[i+1:j], "%d", &n)
		fmt.Fprintf(&b, "$%d", n+offset)
		i = j - 1
	}
	return b.String()
}

// khongDongThiKhongTim trả KHONG_TIM_THAY nếu không có dòng nào bị ảnh hưởng.
func khongDongThiKhongTim(rows int64, err error) error {
	if err != nil {
		return err
	}
	if rows == 0 {
		return errs.KhongTimThay("Không tìm thấy đối tượng")
	}
	return nil
}

// tonTaiTrongPhamVi kiểm một đối tượng (idCol=id) có nằm trong MẢNH PHẠM VI (Lớp 2) không.
// pvSQL/pvArgs do PDP dựng (tham số hoá). pvArgs là $1..$n, id là $(n+1). pvSQL rỗng = không
// ràng buộc phạm vi (AllowAll → caller không gọi hàm này). Dùng kiểm quyền theo đối tượng
// (tải xuống, thao tác ghi) — IDOR/BOLA.
func tonTaiTrongPhamVi(ctx context.Context, pool *pgxpool.Pool, fromSQL, idCol string, id int64, pvSQL string, pvArgs []any) (bool, error) {
	cond := "true"
	if strings.TrimSpace(pvSQL) != "" {
		cond = pvSQL
	}
	args := append([]any{}, pvArgs...)
	args = append(args, id)
	idPh := fmt.Sprintf("$%d", len(args))
	sql := "select exists(select 1 from " + fromSQL + " where (" + cond + ") and " + idCol + "=" + idPh + ")"
	var ok bool
	if err := pool.QueryRow(ctx, sql, args...).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}
