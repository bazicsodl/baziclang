package codegenllvm

import (
	"strings"
	"testing"
)

func TestOptimizeLLVMARCImmortalAndCancelablePairs(t *testing.T) {
	ir := `define i64 @demo(ptr %s) {
entry:
  %lit = getelementptr inbounds ([6 x i8], ptr @.str0, i64 0, i64 0)
  call void @__bazic_rc_retain(ptr %lit)
  call void @__bazic_rc_release(ptr %lit)
  call void @__bazic_rc_retain(ptr null)
  call void @__bazic_rc_retain(ptr %s)
  %n = call i64 @bazic_len(ptr %s)
  call void @__bazic_rc_release(ptr %s)
  ret i64 %n
}
`
	opt, stats := optimizeLLVMARC(ir)
	if stats.ImmortalElided != 3 {
		t.Fatalf("expected 3 immortal/null RC calls elided, got %d\n%s", stats.ImmortalElided, opt)
	}
	if stats.PairsElided != 1 {
		t.Fatalf("expected 1 cancelable retain/release pair elided, got %d\n%s", stats.PairsElided, opt)
	}
	if strings.Contains(opt, "__bazic_rc_retain") || strings.Contains(opt, "__bazic_rc_release") {
		t.Fatalf("expected all redundant RC calls eliminated:\n%s", opt)
	}
}

func TestOptimizeLLVMARCPreservesEscapingAndImpureCalls(t *testing.T) {
	ir := `define void @escape(ptr %s, ptr %slot) {
entry:
  call void @__bazic_rc_retain(ptr %s)
  store ptr %s, ptr %slot, align 8
  call void @__bazic_rc_release(ptr %s)
  call void @__bazic_rc_retain(ptr %s)
  call void @user_side_effect(ptr %s)
  call void @__bazic_rc_release(ptr %s)
  ret void
}
`
	opt, stats := optimizeLLVMARC(ir)
	if stats.PairsElided != 0 {
		t.Fatalf("must NOT elide escaping store or impure call pairs, got %d\n%s", stats.PairsElided, opt)
	}
	if strings.Count(opt, "__bazic_rc_retain") != 2 || strings.Count(opt, "__bazic_rc_release") != 2 {
		t.Fatalf("expected all 4 safety-critical RC calls preserved:\n%s", opt)
	}
}
