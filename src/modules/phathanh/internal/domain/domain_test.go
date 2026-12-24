package domain

import "testing"

func TestDuDieuKienPhatHanh(t *testing.T) {
	if ok, _ := DuDieuKienPhatHanh(BoWaitIssue, 0); !ok {
		t.Fatal("WAIT_ISSUE không còn MUST_FIX phải đủ điều kiện")
	}
	if ok, ly := DuDieuKienPhatHanh("DRAFT", 0); ok || ly == "" {
		t.Fatal("DRAFT phải bị chặn")
	}
	if ok, ly := DuDieuKienPhatHanh(BoWaitIssue, 2); ok || ly == "" {
		t.Fatal("còn MUST_FIX phải bị chặn")
	}
}
