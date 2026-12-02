package todo

import "database/sql"

type Repository struct {
	DB *sql.DB
}

// Todo::all() ba Todo::where('done', $done)->get()
// done *bool: nil mane filter nai, nahole true/false
func (r *Repository) All(done *bool) ([]Todo, error) {
	query := "SELECT id, title, done, created_at FROM todos"
	args := []any{}

	if done != nil {
		query += " WHERE done = ?"
		args = append(args, *done)
	}
	query += " ORDER BY id DESC"

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

// Todo::find($id), na pele sql.ErrNoRows
func (r *Repository) Find(id int) (Todo, error) {
	var t Todo
	err := r.DB.QueryRow(
		"SELECT id, title, done, created_at FROM todos WHERE id = ?", id,
	).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	return t, err
}

// Todo::create()
func (r *Repository) Create(title string) (Todo, error) {
	res, err := r.DB.Exec("INSERT INTO todos (title) VALUES (?)", title)
	if err != nil {
		return Todo{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Todo{}, err
	}
	return r.Find(int(id))
}

// $todo->update()
func (r *Repository) Update(id int, title string, done bool) (Todo, error) {
	if _, err := r.DB.Exec(
		"UPDATE todos SET title = ?, done = ? WHERE id = ?", title, done, id,
	); err != nil {
		return Todo{}, err
	}
	// id na thakle Find sql.ErrNoRows dibe, handler 404 dibe
	return r.Find(id)
}

// $todo->delete()
func (r *Repository) Delete(id int) error {
	res, err := r.DB.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}