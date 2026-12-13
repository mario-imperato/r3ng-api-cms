package apiutil

type ResponseMessage struct {
	// Code           string            `json:"code,omitempty" yaml:"code,omitempty"`
	Msg            string            `json:"msg,omitempty" yaml:"msg,omitempty"`
	AdditionalInfo map[string]string `json:"additional-info,omitempty" yaml:"additional-info,omitempty"`
}
