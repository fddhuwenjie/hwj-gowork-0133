package rules

import (
	"errors"
	"time"

	"cryotransfer/internal/domain/entity"
)

// Rule 1: 样本管必须属于一个存在的冻存盒
func EnsureTubeBoxExists(tube entity.Tube, boxExists bool) error {
	if !boxExists {
		return errors.New("tube must belong to an existing box")
	}
	return nil
}

// Rule 2: 转运箱温度记录仪必须全程在阈值内
func EnsureTemperatureWithinRange(temp, min, max float64) error {
	if temp < min || temp > max {
		return errors.New("temperature out of range")
	}
	return nil
}

// Rule 3: 交接单须双方确认
func EnsureBothPartiesConfirmed(fromSig, toSig string) error {
	if fromSig == "" || toSig == "" {
		return errors.New("both parties must confirm handover")
	}
	return nil
}

// Rule 4: 回库必须扫描盒级条码
func EnsureBoxBarcodeScanned(barcode string) error {
	if barcode == "" {
		return errors.New("box barcode must be scanned for return")
	}
	return nil
}

// Rule 5: 转运箱计划时长必须大于0
func EnsurePlannedDurationPositive(d int) error {
	if d <= 0 {
		return errors.New("planned duration must be positive")
	}
	return nil
}

// Rule 6: 温度记录仪必须有有效校准证书
func EnsureCalibrationValid(cert *entity.CalibrationCert, now time.Time) error {
	if cert == nil {
		return errors.New("calibration certificate missing")
	}
	if now.After(cert.ExpiresAt) {
		return errors.New("calibration certificate expired")
	}
	return nil
}

// Rule 7: 转运箱必须绑定至少一个冻存盒
func EnsureTransportBoxHasBoxes(boxIDs []int64) error {
	if len(boxIDs) == 0 {
		return errors.New("transport box must contain at least one box")
	}
	return nil
}

// Rule 8: 回库复位时所有盒级条码必须匹配
func EnsureReturnBoxCodesMatch(expected []string, actual []string) error {
	if len(expected) != len(actual) {
		return errors.New("box code count mismatch")
	}
	set := make(map[string]bool)
	for _, e := range expected {
		set[e] = true
	}
	for _, a := range actual {
		if !set[a] {
			return errors.New("box code not in expected list")
		}
	}
	return nil
}

// Rule 9: 执行批次操作不能为空
func EnsureBatchNotEmpty(total int) error {
	if total <= 0 {
		return errors.New("batch operation must have at least one item")
	}
	return nil
}

// Rule 10: 超温处置单必须关联有效的转运箱和记录仪
func EnsureOvertempDisposalValid(boxID, loggerID int64) error {
	if boxID <= 0 || loggerID <= 0 {
		return errors.New("invalid transport box or temperature logger id")
	}
	return nil
}

// Rule 11: 已交付（含返库、已终止等后续状态）的转运箱不能再创建交接单。
// 交接只能发生在转运箱尚未交付的阶段；一旦已交付，禁止再发起交接。
func EnsureTransportBoxCanHandover(status entity.TransportStatus) error {
	switch status {
	case entity.TransportPlanned, entity.TransportPrecooling, entity.TransportReady,
		entity.TransportOutbound, entity.TransportInTransit:
		return nil
	default:
		return errors.New("transport box already delivered or in terminal state, cannot create handover")
	}
}
