package kuaishou

import (
	"testing"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "kuaishou" {
		t.Errorf("Scheme = %q, want kuaishou", info.Scheme)
	}
	if len(info.Hosts) == 0 {
		t.Error("Hosts is empty")
	}
	if info.Identity.Binary != "ks" {
		t.Errorf("Identity.Binary = %q, want ks", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in      string
		wantTyp string
		wantID  string
		wantErr bool
	}{
		{"abc123def456", "video", "abc123def456", false},
		{"https://www.kuaishou.com/video/abc123def456", "video", "abc123def456", false},
		{"", "", "", true},
		{"some invalid text with spaces!!!", "", "", true},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Classify(%q): expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("Classify(%q): unexpected error %v", tc.in, err)
			continue
		}
		if typ != tc.wantTyp || id != tc.wantID {
			t.Errorf("Classify(%q) = (%q, %q), want (%q, %q)",
				tc.in, typ, id, tc.wantTyp, tc.wantID)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("video", "abc123def456")
	want := VideoURLPrefix + "abc123def456"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}

	_, err = Domain{}.Locate("unknown", "x")
	if err == nil {
		t.Error("expected error for unknown uriType")
	}
}

func TestCleanVideoID(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abc123", "abc123"},
		{"https://www.kuaishou.com/video/xyz789", "xyz789"},
		{"/video/foo", "foo"},
	}
	for _, tc := range cases {
		got := cleanVideoID(tc.in)
		if got != tc.want {
			t.Errorf("cleanVideoID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLooksLikeVideoID(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"abc123def456ghi", true},
		{"3xwuipmn8vy2pq4", true},
		{"short", false},
		{"has space", false},
		{"HasUpperCase123", false},
	}
	for _, tc := range cases {
		got := looksLikeVideoID(tc.in)
		if got != tc.want {
			t.Errorf("looksLikeVideoID(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
