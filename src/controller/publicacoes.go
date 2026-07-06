package controller

import (
	"api-devbook/src/autenticacao"
	"api-devbook/src/banco"
	"api-devbook/src/model"
	"api-devbook/src/repository"
	"api-devbook/src/respostas"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"errors"

	"github.com/gorilla/mux"
)

func CriarPublicacao(w http.ResponseWriter, r *http.Request) {
	autorID, erro := autenticacao.ExtrairUsuarioID(r)

	if erro != nil {
		respostas.Erro(w, http.StatusUnauthorized, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	usuarioRepository := repository.NovoRepositorioDeUsuarios(db)
	usuario, erro := usuarioRepository.BuscarPorID(autorID)

	if erro != nil {
		respostas.Erro(w, http.StatusNotFound, erro)
		return
	}

	corpoRequisicao, erro := io.ReadAll(r.Body)

	if erro != nil {
		respostas.Erro(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var publicacao model.Publicacao
	if erro := json.Unmarshal(corpoRequisicao, &publicacao); erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	publicacao.Autor = usuario
	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacao.ID, erro = publicacoesRepository.CriarPublicacao(publicacao)

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusCreated, publicacao)

}

func ListarPublicacoes(w http.ResponseWriter, r *http.Request) {
	ID, erro := autenticacao.ExtrairUsuarioID(r)

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacoes, erro := publicacoesRepository.ListarPublicacoes(ID)

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusOK, publicacoes)
}

func BuscarPublicacaoPorId(w http.ResponseWriter, r *http.Request) {
	parametros := mux.Vars(r)
	ID, erro := strconv.ParseUint(parametros["id"], 10, 64)

	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacao, erro := publicacoesRepository.BuscarPorID(ID)

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusOK, publicacao)
}

func AtualizarPublicacao(w http.ResponseWriter, r *http.Request) {
	IDSessao, erro := autenticacao.ExtrairUsuarioID(r)

	parametros := mux.Vars(r)
	IDParametro, erro := strconv.ParseUint(parametros["id"], 10, 64)
	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacaoBanco, erro := publicacoesRepository.BuscarPorID(IDParametro)

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	if publicacaoBanco.Autor.ID != IDSessao {
		respostas.Erro(w, http.StatusForbidden, errors.New("Não é permitido atualizar publicações de outros usuários"))
		return
	}

	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		respostas.Erro(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var publicacao model.Publicacao
	if erro := json.Unmarshal(corpoRequisicao, &publicacao); erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	publicacao.ID = IDParametro
	publicacao.Autor = publicacaoBanco.Autor
	publicacao.Curtidas = publicacaoBanco.Curtidas
	publicacao.CriadaEm = publicacaoBanco.CriadaEm
	erro = publicacoesRepository.AtualizarPublicacao(IDParametro, publicacao)
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusOK, "Publicação atualizada com sucesso")
}

func DeletarPublicacao(w http.ResponseWriter, r *http.Request) {
	IDSessao, erro := autenticacao.ExtrairUsuarioID(r)
	parametros := mux.Vars(r)
	ID, erro := strconv.ParseUint(parametros["id"], 10, 64)
	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacaoBanco, erro := publicacoesRepository.BuscarPorID(ID)

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	if publicacaoBanco.Autor.ID != IDSessao {
		respostas.Erro(w, http.StatusForbidden, errors.New("Não é permitido deletar publicações de outros usuários"))
		return
	}

	erro = publicacoesRepository.DeletarPublicacao(ID)
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusOK, "Publicação deletada com sucesso")
}

func BuscarPublicacoesPorUsuario(w http.ResponseWriter, r *http.Request) {
	parametros := mux.Vars(r)
	ID, erro := strconv.ParseUint(parametros["id"], 10, 64)

	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	publicacoes, erro := publicacoesRepository.BuscarPublicacoesPorUsuario(ID)
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusOK, publicacoes)
}

func CurtirPublicacao(w http.ResponseWriter, r *http.Request) {
	parametros := mux.Vars(r)
	ID, erro := strconv.ParseUint(parametros["id"], 10, 64)

	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()

	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	_, erro = publicacoesRepository.BuscarPorID(ID)

	if erro != nil {
		respostas.Erro(w, http.StatusNotFound, erro)
		return
	}

	erro = publicacoesRepository.CurtirPublicacao(ID)
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusNoContent, nil)
}

func DescurtirPublicacao(w http.ResponseWriter, r *http.Request) {
	parametros := mux.Vars(r)
	ID, erro := strconv.ParseUint(parametros["id"], 10, 64)
	if erro != nil {
		respostas.Erro(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	defer db.Close()

	publicacoesRepository := repository.NovoRepositorioDePublicacoes(db)
	_, erro = publicacoesRepository.BuscarPorID(ID)

	if erro != nil {
		respostas.Erro(w, http.StatusNotFound, erro)
		return
	}

	erro = publicacoesRepository.DescurtirPublicacao(ID)
	if erro != nil {
		respostas.Erro(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JSON(w, http.StatusNoContent, nil)
}
