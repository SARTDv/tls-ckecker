package Modelos

type Info struct {
	ClientMaxAssessments int `json:"clientMaxAssessments"`
	MaxAssessments       int `json:"maxAssessments"`
	CurrentAssessments   int `json:"currentAssessments"`
	NewAssessmentCoolOff int `json:"newAssessmentCoolOff"`
}

type Host struct {
	Host      string     `json:"host"`
	Port      int        `json:"port"`
	Protocol  string     `json:"protocol"`
	Status    string     `json:"Status"`
	Endpoints []Endpoint `json:"endpoints,omitempty"`
}

type Endpoint struct {
	IPAddress   string         `json:"ipAddress"`
	Grade       string         `json:"grade"`
	HasWarnings bool           `json:"hasWarnings"`
	Details     EndpointDetail `json:"details"`
}

type EndpointDetail struct {
	Protocols      []Protocol `json:"protocols"`
	Key            Key        `json:"key"`
	Cert           Cert       `json:"cert"`
	ForwardSecrecy int        `json:"forwardSecrecy"`
	Heartbleed     bool       `json:"heartbleed"`
	Poodle         bool       `json:"poodle"`
	Freak          bool       `json:"freak"`
	Logjam         bool       `json:"logjam"`
	HstsPolicy     HstsPolicy `json:"hstsPolicy"`
}

type Key struct {
	Size     int    `json:"size"`
	Alg      string `json:"alg"`
	Strength int    `json:"strength"`
}

type Cert struct {
	Subjet      string   `json:"subject"`
	CommonNames []string `json:"commonNames,omitempty"`
	AltNames    []string `json:"altNames,omitempty"`
	Issues      int      `json:"issues"`
}

type Protocol struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type HstsPolicy struct {
	Status string `json:"status"`
	MaxAge int64  `json:"maxAge"`
}

type Status struct {
	Status string `json:"Status"`
}
