package repo

import (
	"Smart-savings/content-api/internal/db"
	"Smart-savings/content-api/internal/models"
)

func CreateUser(u *models.User) error {
	query := `INSERT INTO users (username, income) VALUES ($1, $2)`
	_, err := db.DB.Exec(query, u.Username, u.Income)
	return err
}

func GetAllUsers() ([]models.User, error) {
	rows, err := db.DB.Query(`SELECT id, username, income FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Income); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func GetUserByID(id int) (models.User, error) {
	var u models.User
	query := `SELECT id, username, income FROM users WHERE id=$1`
	err := db.DB.QueryRow(query, id).Scan(&u.ID, &u.Username, &u.Income)
	return u, err
}

func UpdateUserIncome(id int, income float64) error {
	_, err := db.DB.Exec(`UPDATE users SET income=$1 WHERE id=$2`, income, id)
	return err
}

func DeleteUser(id int) error {
	_, err := db.DB.Exec(`DELETE FROM users WHERE id=$1`, id)
	return err
}
