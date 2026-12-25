package detect

// DetectionDbFactory stores the DB detector list and asks which condition
// a field matches. Laravel Go has no container, so the detector is built here.
type DetectionDbFactory struct {
	detections []string
	host       Host
}

// NewDetectionDbFactory stores a copy of the detections list.
func NewDetectionDbFactory(detections []string) DetectionDbFactory {
	copied := make([]string, len(detections))
	copy(copied, detections)
	return DetectionDbFactory{detections: copied}
}

// Detections returns the detector list given at construction.
func (f DetectionDbFactory) Detections() []string {
	copied := make([]string, len(f.detections))
	copy(copied, f.detections)
	return copied
}

// BuildDetections returns the condition name for a field and its values.
func (f DetectionDbFactory) BuildDetections(field string, params any) string {
	d := NewDetectorConditionDbCondition(f.detections)
	d.host = f.host
	return d.Detect(field, params)
}

// WithHost lets custom detectors registered on the package run.
func (f DetectionDbFactory) WithHost(host Host) DetectionDbFactory {
	f.host = host
	return f
}
