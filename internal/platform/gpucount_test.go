package platform

import "testing"

func TestTheCountersAreSummedForTheOtherProcessesOnTheCard(t *testing.T) {
	const card = "0x00000000_0x0000d1f5"
	memory := parseEngines([]namedValue{
		{"pid_10_luid_0x00000000_0x0000D1F5_phys_0", 2 << 30},
		{"pid_20_luid_0x00000000_0x0000D1F5_phys_0", 512 << 20},
		{"pid_20_luid_0x00000000_0x0000A001_phys_0", 1 << 20},
		{"not a process", 1 << 40},
	})
	if got := busiestCard(memory); got != card {
		t.Fatalf("the card: %q, want %q", got, card)
	}
	engines := parseEngines([]namedValue{
		{"pid_10_luid_0x00000000_0x0000D1F5_phys_0_eng_0_engtype_3D", 30},
		{"pid_10_luid_0x00000000_0x0000D1F5_phys_0_eng_1_engtype_Cuda", 40}, // our own worker
		{"pid_20_luid_0x00000000_0x0000D1F5_phys_0_eng_0_engtype_3D", 12},
		{"pid_20_luid_0x00000000_0x0000D1F5_phys_0_eng_5_engtype_VideoEncode", 8},
		{"pid_30_luid_0x00000000_0x0000A001_phys_0_eng_0_engtype_3D", 90}, // the built-in card
	})
	pct, enc := othersUse(engines, []int{10}, card)
	if pct != 20 || enc != 8 {
		t.Errorf("others' use %d%%, encoder %d%%; want 20%%, 8%%", pct, enc)
	}
	if mb := othersMemory(memory, []int{10}, card); mb != 512 {
		t.Errorf("others' memory %d MB, want 512", mb)
	}
	if per := memoryByProcess(memory, card); per[10] != 2048 || per[20] != 512 || len(per) != 2 {
		t.Errorf("each process's memory on the card: %v, want 10: 2048, 20: 512", per)
	}
	if pct, _ := othersUse(engines, nil, ""); pct != 100 {
		t.Errorf("every engine of every card: %d%%, want it held to 100", pct)
	}
}

func TestDescendantsFollowTheTreeOnce(t *testing.T) {
	children := map[int][]int{1: {2, 3}, 2: {4}, 4: {1}, 9: {10}}
	got := descendants(1, children)
	if len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Errorf("descendants of 1: %v, want [2 3 4]", got)
	}
}
