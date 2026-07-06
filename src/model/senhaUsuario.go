package model

type Senha struct {
	SenhaAtual string `json:"senhaAtual,omitempty"`
	NovaSenha  string `json:"novaSenha,omitempty"`
}
