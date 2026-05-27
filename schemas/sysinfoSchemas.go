package schemas

type SystemInfo struct {
	CPU     any `json:"cpu" yaml:"cpu" xml:"cpu"`
	RAM     any `json:"ram" yaml:"ram" xml:"ram"`
	Disk    any `json:"disk" yaml:"disk" xml:"disk"`
	Network any `json:"network" yaml:"network" xml:"network"`
	OS      any `json:"os" yaml:"os" xml:"os"`
}
