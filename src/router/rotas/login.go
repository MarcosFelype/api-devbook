package rotas

import (
	"api-devbook/src/controller"
	"net/http"
)

var rotaLogin Rotas = Rotas{
	URI:                "/usuarios/login",
	Metodo:             http.MethodPost,
	Funcao:             controller.LoginUsuario,
	RequerAutenticacao: false,
}
