package repository

import (
	"api-devbook/src/model"
	"database/sql"
)

type Publicacoes struct {
	db *sql.DB
}

func NovoRepositorioDePublicacoes(db *sql.DB) *Publicacoes {
	return &Publicacoes{db}
}

func (repo Publicacoes) CriarPublicacao(publicacao model.Publicacao) (uint64, error) {
	statement, erro := repo.db.Prepare("INSERT INTO publicacoes (titulo, conteudo, autor_id) VALUES (?,?,?)")

	if erro != nil {
		return 0, erro
	}

	defer statement.Close()

	resultado, erro := statement.Exec(publicacao.Titulo, publicacao.Conteudo, publicacao.Autor.ID)

	ID, erro := resultado.LastInsertId()

	if erro != nil {
		return 0, erro
	}

	return uint64(ID), nil
}

func (repo Publicacoes) BuscarPorID(ID uint64) (model.Publicacao, error) {
	linha, erro := repo.db.Query(`
	SELECT p.*, u.nick 
	FROM publicacoes p
	inner join usuarios u on u.id = p.autor_id
	WHERE p.id = ?
	`, ID)

	if erro != nil {
		return model.Publicacao{}, erro
	}

	defer linha.Close()

	var publicacao model.Publicacao

	if linha.Next() {
		linha.Scan(
			&publicacao.ID,
			&publicacao.Titulo,
			&publicacao.Conteudo,
			&publicacao.Autor.ID,
			&publicacao.Curtidas,
			&publicacao.CriadaEm,
			&publicacao.Autor.Nick,
		)
	}

	return publicacao, nil

}

func (repo Publicacoes) ListarPublicacoes(ID uint64) ([]model.Publicacao, error) {
	linhas, erro := repo.db.Query(`
	SELECT p.*, u.nick
	FROM publicacoes p
	inner join usuarios u on u.id = p.autor_id
	inner join seguidores s on s.id_usuario = u.id
	WHERE s.id_seguidor = ? OR s.id_usuario = ?
	ORDER BY p.criadaEm DESC
	`, ID, ID)

	if erro != nil {
		return nil, erro
	}

	defer linhas.Close()

	var publicacoes []model.Publicacao

	for linhas.Next() {
		var publicacao model.Publicacao

		if erro := linhas.Scan(
			&publicacao.ID,
			&publicacao.Titulo,
			&publicacao.Conteudo,
			&publicacao.Autor.ID,
			&publicacao.Curtidas,
			&publicacao.CriadaEm,
			&publicacao.Autor.Nick,
		); erro != nil {
			return nil, erro
		}

		publicacoes = append(publicacoes, publicacao)
	}

	return publicacoes, nil

}

func (repo Publicacoes) BuscarPublicacoesPorUsuario(ID uint64) ([]model.Publicacao, error) {
	linhas, erro := repo.db.Query(`
	SELECT p.*, u.nick
	FROM publicacoes p
	INNER JOIN usuarios u on p.autor_id = u.id
	WHERE p.autor_id = ?
	ORDER BY p.criadaEm DESC
	`, ID)

	if erro != nil {
		return nil, erro
	}

	var publicacoes []model.Publicacao

	for linhas.Next() {
		var publicacao model.Publicacao
		if erro := linhas.Scan(
			&publicacao.ID,
			&publicacao.Titulo,
			&publicacao.Conteudo,
			&publicacao.Autor.ID,
			&publicacao.Curtidas,
			&publicacao.CriadaEm,
			&publicacao.Autor.Nick,
		); erro != nil {
			return nil, erro
		}
		publicacoes = append(publicacoes, publicacao)
	}

	return publicacoes, nil
}

func (repo Publicacoes) AtualizarPublicacao(IDPublicacao uint64, publicacao model.Publicacao) error {
	statement, erro := repo.db.Prepare("UPDATE publicacoes SET titulo = ?, conteudo = ? WHERE id = ?")
	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(publicacao.Titulo, publicacao.Conteudo, IDPublicacao)

	if erro != nil {
		return erro
	}

	return nil
}

func (repo Publicacoes) DeletarPublicacao(ID uint64) error {
	statement, erro := repo.db.Prepare("DELETE FROM publicacoes WHERE id = ?")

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

func (repo Publicacoes) CurtirPublicacao(ID uint64) error {
	statement, erro := repo.db.Prepare("UPDATE publicacoes set curtidas = curtidas + 1 WHERE id = ?")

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

func (repo Publicacoes) DescurtirPublicacao(ID uint64) error {
	statement, erro := repo.db.Prepare(
		`UPDATE publicacoes set curtidas =
	CASE WHEN curtidas > 0 THEN 
		curtidas - 1
	ELSE 0 END
	WHERE id = ?`)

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
