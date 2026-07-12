package repository

import (
	"context"

	"github.com/jobqueue/internals/db"
	"github.com/jobqueue/internals/models"
)

func CreateJob(job models.Job) error {

	_, err := db.DB.Exec(
		context.Background(),
		`INSERT INTO jobs(id,type,payload)
		 VALUES($1,$2,$3)`,
		job.ID,
		job.Type,
		job.Payload,
	)

	return err
}

func GetJobByID(id string) (models.Job, error) {

	var job models.Job

	err := db.DB.QueryRow(
		context.Background(),
		`SELECT id,type,payload,status
		 FROM jobs
		 WHERE id=$1`,
		id,
	).Scan(
		&job.ID,
		&job.Type,
		&job.Payload,
		&job.Status,
	)

	return job, err
}