package unified

import (
	"reflect"
	"testing"
)

func TestDtalkDingChannelRegistered(t *testing.T) {
	channel, ok := GetGlobalChannelRegistry().GetChannel("DtalkDing")
	if !ok {
		t.Fatal("DtalkDing channel is not registered")
	}

	if got := channel.GetSupportedFormats(); !reflect.DeepEqual(got, []string{"text"}) {
		t.Fatalf("DtalkDing supported formats = %#v, want [text]", got)
	}
}

func TestDtalkRobotChannelRegistered(t *testing.T) {
	channel, ok := GetGlobalChannelRegistry().GetChannel("DtalkRobot")
	if !ok {
		t.Fatal("DtalkRobot channel is not registered")
	}

	if got := channel.GetSupportedFormats(); !reflect.DeepEqual(got, []string{"text", "markdown"}) {
		t.Fatalf("DtalkRobot supported formats = %#v, want [text markdown]", got)
	}
}
