package repo

import (
	"Smart-savings/content-api/internal/db"
	"Smart-savings/content-api/internal/models"
)

func GetAllPayments() ([]models.Payment, error) {
	rows, err := db.DB.Query("SELECT id, user_id, name, amount, frequency, category, next_payment FROM payments")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Amount, &p.Frequency, &p.Category, &p.NextPayment); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, nil
}

func CreatePayment(p models.Payment) error {
	_, err := db.DB.Exec(`
		INSERT INTO payments (user_id, name, amount, frequency, category, next_payment)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, p.UserID, p.Name, p.Amount, p.Frequency, p.Category, p.NextPayment)
	return err
}

func DeletePayment(id int64) error {
	_, err := db.DB.Exec("DELETE FROM payments WHERE id=$1", id)
	return err
}
