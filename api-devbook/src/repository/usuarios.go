package repository

import (
	"api-devbook/src/model"
	"database/sql"
	"fmt"
)

type Usuarios struct {
	db *sql.DB
}

// Cria uma instância do repositório de usuários
func NovoRepositorioDeUsuarios(db *sql.DB) *Usuarios {
	return &Usuarios{db}
}

func (repo Usuarios) Criar(Usuario model.Usuario) (uint64, error) {
	statment, erro := repo.db.Prepare("INSERT INTO usuarios (nome, nick, email,senha) VALUES (?,?,?,?)")

	if erro != nil {
		return 0, erro
	}

	defer statment.Close()

	result, erro := statment.Exec(Usuario.Nome, Usuario.Nick, Usuario.Email, Usuario.Senha)

	if erro != nil {
		return 0, erro
	}

	ID, erro := result.LastInsertId()

	return uint64(ID), nil
}

func (repo Usuarios) BuscarPorEmail(email string) (model.Usuario, error) {
	linha, erro := repo.db.Query("SELECT id, senha FROM usuarios WHERE email = ?", email)
	if erro != nil {
		return model.Usuario{}, erro
	}

	defer linha.Close()

	var usuario model.Usuario

	if linha.Next() {
		if erro := linha.Scan(&usuario.ID, &usuario.Senha); erro != nil {
			return model.Usuario{}, erro
		}
	}

	return usuario, nil
}

func (repo Usuarios) Listar(nomeOuNick string) ([]model.Usuario, error) {

	nomeOuNickFormatado := fmt.Sprintf("%%%s%%", nomeOuNick)
	linhas, erro := repo.db.Query("SELECT id, nome, nick, email FROM usuarios WHERE nome LIKE ? OR nick LIKE ?", nomeOuNickFormatado, nomeOuNickFormatado)

	if erro != nil {
		return nil, erro
	}

	defer linhas.Close()

	var usuarios []model.Usuario

	for linhas.Next() {
		var usuario model.Usuario
		if erro := linhas.Scan(&usuario.ID, &usuario.Nome, &usuario.Nick, &usuario.Email); erro != nil {
			return nil, erro
		}

		usuarios = append(usuarios, usuario)

	}

	return usuarios, nil
}

func (repo Usuarios) BuscarPorID(ID uint64) (model.Usuario, error) {
	linhas, erro := repo.db.Query("SELECT id, nome, nick, email FROM usuarios WHERE id = ?", ID)

	if erro != nil {
		return model.Usuario{}, erro
	}

	defer linhas.Close()

	var usuario model.Usuario

	if linhas.Next() {
		if erro := linhas.Scan(
			&usuario.ID,
			&usuario.Nome,
			&usuario.Nick,
			&usuario.Email,
		); erro != nil {
			return model.Usuario{}, erro
		}
	}

	return usuario, nil
}

func (repo Usuarios) Atualizar(ID uint64, usuario model.Usuario) error {
	statement, erro := repo.db.Prepare("UPDATE usuarios set nome = ?, nick = ?, email = ? WHERE id = ?")

	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(usuario.Nome, usuario.Nick, usuario.Email, ID)
	if erro != nil {
		return erro
	}

	return nil
}

func (repo Usuarios) Deletar(ID uint64) error {
	statement, erro := repo.db.Prepare("DELETE FROM usuarios WHERE id = ?")

	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(ID)

	if erro != nil {
		return erro
	}

	return nil
}

func (repo Usuarios) Seguir(usuarioID, seguidorID uint64) error {
	statement, erro := repo.db.Prepare("INSERT IGNORE INTO seguidores (id_usuario, id_seguidor) VALUES (?,?)") // a cláusula IGNORE evita que ocorram registros duplicados na tabela de seguidores. No entanto, não gera erro.

	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(usuarioID, seguidorID)

	if erro != nil {
		return erro
	}

	return nil
}

func (repo Usuarios) PararDeSeguir(usuarioID, seguidorID uint64) error {
	statement, erro := repo.db.Prepare("DELETE FROM seguidores WHERE id_usuario = ? AND id_seguidor = ?")

	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(usuarioID, seguidorID)

	if erro != nil {
		return erro
	}

	return nil
}

func (repo Usuarios) ListarSeguidores(ID uint64) ([]model.Usuario, error) {
	linhas, erro := repo.db.Query(
		`
		SELECT u.id, u.nome, u.nick, u.email, u.criado_em
		FROM usuarios u
		INNER JOIN seguidores s ON u.id = s.id_seguidor
		WHERE s.id_usuario = ?
		`,
		ID,
	)

	if erro != nil {
		return nil, erro
	}

	defer linhas.Close()

	var seguidores []model.Usuario

	for linhas.Next() {
		var seguidor model.Usuario
		if erro := linhas.Scan(
			&seguidor.ID,
			&seguidor.Nome,
			&seguidor.Nick,
			&seguidor.Email,
			&seguidor.CriadoEm,
		); erro != nil {
			return nil, erro
		}
		seguidores = append(seguidores, seguidor)
	}

	return seguidores, nil
}

func (repo Usuarios) ListarSeguindo(ID uint64) ([]model.Usuario, error) {
	linhas, erro := repo.db.Query(
		`
		SELECT u.id, u.nome, u.nick, u.email, u.criado_em
		FROM usuarios u
		INNER JOIN seguidores s ON u.id = s.id_usuario
		WHERE s.id_seguidor = ?
		`,
		ID,
	)

	if erro != nil {
		return nil, erro
	}

	defer linhas.Close()

	var usuariosSeguindo []model.Usuario

	for linhas.Next() {
		var usuarioSeguindo model.Usuario
		if erro := linhas.Scan(
			&usuarioSeguindo.ID,
			&usuarioSeguindo.Nome,
			&usuarioSeguindo.Nick,
			&usuarioSeguindo.Email,
			&usuarioSeguindo.CriadoEm,
		); erro != nil {
			return nil, erro
		}
		usuariosSeguindo = append(usuariosSeguindo, usuarioSeguindo)
	}

	return usuariosSeguindo, nil
}

func (repo Usuarios) BuscarSenha(ID uint64) (string, error) {
	linha, erro := repo.db.Query("SELECT senha FROM usuarios WHERE id = ?", ID)
	if erro != nil {
		return "", erro
	}

	defer linha.Close()

	var senha model.Senha
	if linha.Next() {
		linha.Scan(&senha.SenhaAtual)
	}

	return senha.SenhaAtual, nil
}

func (repo Usuarios) AtualizarSenha(ID uint64, novaSenha string) error {

	statement, erro := repo.db.Prepare("UPDATE usuarios set senha = ? WHERE id = ?")
	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(novaSenha, ID)
	if erro != nil {
		return erro
	}

	return nil
}
