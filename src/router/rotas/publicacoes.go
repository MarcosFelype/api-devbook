package rotas

import (
	"api-devbook/src/controller"
	"net/http"
)

var rotasPublicacoes = []Rotas{
	{
		URI:                "/publicacoes",
		Metodo:             http.MethodPost,
		Funcao:             controller.CriarPublicacao,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes",
		Metodo:             http.MethodGet,
		Funcao:             controller.ListarPublicacoes,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes/{id}",
		Metodo:             http.MethodGet,
		Funcao:             controller.BuscarPublicacaoPorId,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes/{id}",
		Metodo:             http.MethodPut,
		Funcao:             controller.AtualizarPublicacao,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes/{id}",
		Metodo:             http.MethodDelete,
		Funcao:             controller.DeletarPublicacao,
		RequerAutenticacao: true,
	},
	{
		URI:                "/usuarios/{id}/publicacoes",
		Metodo:             http.MethodGet,
		Funcao:             controller.BuscarPublicacoesPorUsuario,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes/{id}/curtir",
		Metodo:             http.MethodPatch,
		Funcao:             controller.CurtirPublicacao,
		RequerAutenticacao: true,
	},
	{
		URI:                "/publicacoes/{id}/descurtir",
		Metodo:             http.MethodPatch,
		Funcao:             controller.DescurtirPublicacao,
		RequerAutenticacao: true,
	},
}
