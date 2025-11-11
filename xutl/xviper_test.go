package xutil_test

import (
	xutil "lotteryToday/xutl"
	"testing"
)

func TestNewViperReader(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want *xutil.ViperReader
	}{
		// TODO: Add test cases.
		{
			name: "TestNewViperReader",
			want: &xutil.ViperReader{
				FileName: "srv",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := xutil.NewViperReader().SetFileName("srv").Read()
			// TODO: update the condition below to compare got with tt.want.
			if got != nil {
				t.Errorf("NewViperReader() = %v, want %v", got, tt.want)
			}
		})
	}
}
