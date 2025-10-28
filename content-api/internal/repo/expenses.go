package repo

import (
	"Smart-savings/content-api/internal/db"
	"Smart-savings/content-api/internal/models"
)

func GetAllExpenses() ([]models.Expense, error) {
	rows, err := db.DB.Query(`SELECT id, user_id, note, amount, category, created_at FROM expenses`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var e models.Expense
		if err := rows.Scan(&e.ID, &e.UserID, &e.Note, &e.Amount, &e.Category, &e.CreatedAt); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, nil
}

func CreateExpense(e models.Expense) error {
	_, err := db.DB.Exec(`
		INSERT INTO expenses (user_id, note, amount, category)
		VALUES ($1, $2, $3, $4)
	`, e.UserID, e.Note, e.Amount, e.Category)
	return err
}

func DeleteExpense(id int) error {
	_, err := db.DB.Exec("DELETE FROM expenses WHERE id=$1", id)
	return err
}
