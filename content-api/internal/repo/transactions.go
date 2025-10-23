package repo

import (
	"Smart-savings/content-api/internal/db"
	"Smart-savings/content-api/internal/models"
)

func CreateTransaction(t *models.Transaction) error {
	_, err := db.DB.Exec(
		`INSERT INTO transactions (user_id, amount, category, created_at)
		 VALUES ($1, $2, $3, NOW())`,
		t.UserID, t.Amount, t.Category)
	return err
}

func GetTransactionsByUser(userID int) ([]models.Transaction, error) {
	rows, err := db.DB.Query(
		`SELECT id, user_id, amount, category, created_at
		 FROM transactions WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.Amount, &t.Category, &t.CreatedAt); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}

	return txs, nil
}

func DeleteTransaction(id int) error {
	_, err := db.DB.Exec(`DELETE FROM transactions WHERE id=$1`, id)
	return err
}
