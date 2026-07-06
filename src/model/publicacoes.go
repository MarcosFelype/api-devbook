package model

type Publicacao struct {
	ID       uint64  `json:"id,omitempty"`
	Titulo   string  `json:"titulo,omitempty"`
	Conteudo string  `json:"conteudo,omitempty"`
	Autor    Usuario `json:"autor,omitempty"`
	Curtidas uint64  `json:"curtidas"`
	CriadaEm string  `json:"criadaEm,omitempty"`
}
