package engine

import (
	"errors"
	"testing"

	pkgerrors "github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

// TestBizStop_ErrorsAs — контракт классификации (R5.22, AC-ERR.2): типизированный бизнес-стоп
// распознаётся errors.As первым шагом классификации супервизора.
func TestBizStop_ErrorsAs(t *testing.T) {
	bs := &BizStop{Symbol: "SBER@MISX"}

	var target *BizStop
	require.True(t, errors.As(bs, &target))
	require.Equal(t, "SBER@MISX", target.Symbol)
}

// TestBizStop_ErrorsAsWrapped — pkg/errors реализует Unwrap(), поэтому errors.As пронзает обёртку
// (движок может заворачивать бизнес-стоп в errors.Wrap без потери классификации).
func TestBizStop_ErrorsAsWrapped(t *testing.T) {
	bs := pkgerrors.Wrap(&BizStop{Symbol: "MXI@MISX"}, "engine wrap")

	var target *BizStop
	require.True(t, errors.As(bs, &target))
	require.Equal(t, "MXI@MISX", target.Symbol)
}

// TestBizStop_NotMatched — обычная ошибка (краш) НЕ классифицируется как бизнес-стоп.
func TestBizStop_NotMatched(t *testing.T) {
	generic := errors.New("strategy failed N times")

	var target *BizStop
	require.False(t, errors.As(generic, &target))
}
