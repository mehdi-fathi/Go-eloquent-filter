package detect

import "github.com/mehdi-fathi/eloquent-filter/model"

// DetectionEloquentFactory stores the Eloquent detector list and asks which
// condition a field matches.
type DetectionEloquentFactory struct {
	detections []string
	customSign string
	host       Host
}

// NewDetectionEloquentFactory stores a copy of the detections list.
func NewDetectionEloquentFactory(detections []string) DetectionEloquentFactory {
	copied := make([]string, len(detections))
	copy(copied, detections)
	return DetectionEloquentFactory{detections: copied, customSign: "filterCustom"}
}

// WithCustomSign sets the custom method prefix used for override checks.
func (f DetectionEloquentFactory) WithCustomSign(sign string) DetectionEloquentFactory {
	if sign != "" {
		f.customSign = sign
	}
	return f
}

// Detections returns the detector list given at construction.
func (f DetectionEloquentFactory) Detections() []string {
	copied := make([]string, len(f.detections))
	copy(copied, f.detections)
	return copied
}

// BuildDetections returns the condition name for a field, its values, and the model.
func (f DetectionEloquentFactory) BuildDetections(field string, params any, m *model.FilterModel) (string, error) {
	whiteList := []string{}
	hasOverride := false
	className := ""
	sign := f.customSign
	if sign == "" {
		sign = "filterCustom"
	}
	if m != nil {
		whiteList = m.WhiteListFilter()
		hasOverride = m.HasOverrideMethod(field, sign)
		className = m.Name
	}
	d := NewDetectorConditionCondition(f.detections)
	d.host = f.host
	return d.Detect(field, params, whiteList, hasOverride, className)
}

// WithHost lets custom detectors registered on the package run.
func (f DetectionEloquentFactory) WithHost(host Host) DetectionEloquentFactory {
	f.host = host
	return f
}
