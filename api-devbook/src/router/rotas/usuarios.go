package rotas

import (
	"api-devbook/src/controller"
	"net/http"
)

var rotasUsuarios = []Rotas{
	{
		URI:                "/usuarios",
		Metodo:             http.MethodPost,
		Funcao:             controller.CriarUsuario,
		RequerAutenticacao: false,
	},
	{
		URI:                "/usuarios",
		Metodo:             http.MethodGet,
		Funcao:             controller.ListarUsuarios,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}",
		Metodo:             http.MethodGet,
		Funcao:             controller.ListarUsuarioPorId,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}",
		Metodo:             http.MethodPut,
		Funcao:             controller.AtualizarUsuario,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}",
		Metodo:             http.MethodDelete,
		Funcao:             controller.DeletarUsuario,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{usuarioId}/seguir",
		Metodo:             http.MethodPost,
		Funcao:             controller.SeguirUsuario,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{usuarioId}/parar-de-seguir",
		Metodo:             http.MethodDelete,
		Funcao:             controller.PararDeSeguirUsuario,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}/seguidores",
		Metodo:             http.MethodGet,
		Funcao:             controller.ListarSeguidores,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}/seguidores",
		Metodo:             http.MethodGet,
		Funcao:             controller.ListarSeguindo,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}/atualizar-senha",
		Metodo:             http.MethodPatch,
		Funcao:             controller.AtualizarSenha,
		RequerAutenticacao: true,
	},
}
