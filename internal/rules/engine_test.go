package rules

import "testing"

func TestTinhSoNgaySeparatesWeekdaysAndWeekend(t *testing.T) {
	tong, hanhChinh, err := TinhSoNgay("2026-11-28", "2026-11-29")
	if err != nil {
		t.Fatal(err)
	}
	if tong != 2 || hanhChinh != 0 {
		t.Fatalf("weekend range: total=%d weekdays=%d, want 2/0", tong, hanhChinh)
	}

	tong, hanhChinh, err = TinhSoNgay("2026-11-27", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if tong != 4 || hanhChinh != 2 {
		t.Fatalf("mixed range: total=%d weekdays=%d, want 4/2", tong, hanhChinh)
	}
}

func TestReasonTextMinimumLength(t *testing.T) {
	for _, reason := range []string{"", "a", "đi khám", "  đi   khám  "} {
		if _, err := validateLyDoTranhThu("TRANH_THU", 1, reason); err == nil {
			t.Fatalf("reason %q should fail minimum word count", reason)
		}
	}
	for _, reason := range []string{"Đưa con đi khám", "đi khám bác sĩ", "công tác tại đơn vị"} {
		if _, err := validateLyDoTranhThu("TRANH_THU", 1, reason); err != nil {
			t.Fatalf("reason %q should pass minimum word count: %v", reason, err)
		}
	}

	normalized, err := validateLyDoTranhThu("TRANH_THU", 0, " lý do cuối tuần ")
	if err != nil || normalized != "" {
		t.Fatalf("weekend reason should be cleared, got %q err=%v", normalized, err)
	}
	normalized, err = validateLyDoTranhThu("PHEP", 1, " lý do phép ")
	if err != nil || normalized != "" {
		t.Fatalf("leave reason should be cleared, got %q err=%v", normalized, err)
	}
}
