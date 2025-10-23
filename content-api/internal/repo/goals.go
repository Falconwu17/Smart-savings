package repo

import (
	"Smart-savings/content-api/internal/db"
	"Smart-savings/content-api/internal/models"
)

func CreateGoal(g *models.Goal) error {
	_, err := db.DB.Exec(
		`INSERT INTO goals (user_id, title, target, current_amount, due_date, created_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())`,
		g.UserID, g.Title, g.Target, g.CurrentAmount, g.DueDate)
	return err
}

func GetGoalsByUser(userID int) ([]models.Goal, error) {
	rows, err := db.DB.Query(
		`SELECT id, user_id, title, target, current_amount, due_date, created_at
		 FROM goals WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []models.Goal
	for rows.Next() {
		var g models.Goal
		if err := rows.Scan(&g.ID, &g.UserID, &g.Title, &g.Target, &g.CurrentAmount, &g.DueDate, &g.CreatedAt); err != nil {
			return nil, err
		}
		goals = append(goals, g)
	}
	return goals, nil
}

func UpdateGoalAmount(id int, amount float64) error {
	_, err := db.DB.Exec(`UPDATE goals SET current_amount=$1 WHERE id=$2`, amount, id)
	return err
}

func DeleteGoal(id int) error {
	_, err := db.DB.Exec(`DELETE FROM goals WHERE id=$1`, id)
	return err
}
