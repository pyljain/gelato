package store

import (
	"context"
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Client *sql.DB
}

func NewSqlite(connectionString string) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", connectionString)
	if err != nil {
		return nil, err
	}

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS LIBRARIES 
		(ID INTEGER NOT NULL PRIMARY KEY, 
		NAME TEXT);
	`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return nil, err
	}

	sqlStmt = `
	CREATE TABLE IF NOT EXISTS FILES 
		(ID INTEGER NOT NULL PRIMARY KEY, 
		PATH TEXT,
		LIBRARY_ID INTEGER,
		FOREIGN KEY(LIBRARY_ID) REFERENCES LIBRARIES(ID));
	`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return nil, err
	}

	return &Sqlite{Client: db}, nil
}

func (d *Sqlite) CreateLibrary(ctx context.Context, name string) error {
	queryStmt := `INSERT INTO LIBRARIES (NAME) VALUES (?)`

	_, err := d.Client.ExecContext(ctx, queryStmt, name)
	if err != nil {
		return err
	}

	return nil
}

func (d *Sqlite) DeleteLibrary(ctx context.Context, name string) error {
	queryStmt := `DELETE FROM LIBRARIES WHERE NAME = ?`

	_, err := d.Client.ExecContext(ctx, queryStmt, name)
	if err != nil {
		return err
	}

	return nil
}

func (d *Sqlite) getLibraryIdByName(ctx context.Context, name string) (int, error) {
	queryStmt := `SELECT ID FROM LIBRARIES WHERE NAME = ?`
	row := d.Client.QueryRowContext(ctx, queryStmt, name)
	if row.Err() != nil {
		return -1, row.Err()
	}

	var libraryId int
	err := row.Scan(&libraryId)
	if err != nil {
		return -1, err
	}

	return libraryId, nil
}

func (d *Sqlite) AddFileToLibrary(ctx context.Context, filePath, libraryName string) error {

	libraryId, err := d.getLibraryIdByName(ctx, libraryName)
	if err != nil {
		return err
	}

	queryStmt := `INSERT INTO FILES (PATH, LIBRARY_ID) VALUES (?, ?)`

	_, err = d.Client.ExecContext(ctx, queryStmt, filePath, libraryId)
	if err != nil {
		return err
	}

	return nil
}
