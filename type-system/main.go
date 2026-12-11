package main

import (
	"errors"
	"fmt"
)

var ErrJobNotFound = errors.New("job not found")

type BaseJob struct {
	ID        int
	Owner     string
	Attempts  int
	Completed bool
}

type EmailJob struct {
	BaseJob
	Recipient string
	Subject   string
}

type WebhookJob struct {
	BaseJob
	Retries int
	URL     string
}

func (b BaseJob) Info() string {
	return fmt.Sprintf(
		"[%d] owner=%s attempts=%d completed=%t",
		b.ID, b.Owner, b.Attempts, b.Completed,
	)
}

func (b *BaseJob) MarkDone() {
	b.Completed = true
	b.Attempts++
}

type JobError struct {
	JobID  int
	Reason string
}

func (j *JobError) Error() string {
	return fmt.Sprintf("Job: %d Reason: %s", j.JobID, j.Reason)
}

type Executable interface {
	fmt.Stringer
	Execute() error
}

func (e EmailJob) String() string {
	return fmt.Sprintf(
		"EmailJob: %s -> %s",
		e.Owner,
		e.Recipient,
	)
}

func (e *EmailJob) Execute() error {
	if e.Recipient == "" {
		return &JobError{
			JobID:  e.ID,
			Reason: "Recipient is missing",
		}
	}

	fmt.Printf(
		"Sending emails to %s with %s\n",
		e.Recipient,
		e.Subject,
	)

	e.MarkDone()

	return nil
}

func (w WebhookJob) String() string {
	return fmt.Sprintf(
		"WebhookJob: %s -> %s",
		w.Owner,
		w.URL,
	)
}

func (w *WebhookJob) Execute() error {
	if w.URL == "" {
		return &JobError{
			JobID:  w.ID,
			Reason: "webhook URL is missing",
		}
	}

	if w.Retries < 0 {
		return &JobError{
			JobID:  w.ID,
			Reason: "Retry Count exceeded",
		}
	}

	fmt.Printf(
		"Sending Webhook requests from %s (retries: %d)\n",
		w.URL,
		w.Retries,
	)

	w.MarkDone()
	return nil
}

func RunAll(jobs []Executable) {
	for _, job := range jobs {
		fmt.Println("\nExecuting:", job.String())

		err := job.Execute()

		if err != nil {
			var jobErr *JobError

			if errors.As(err, &jobErr) {
				fmt.Println("Job execution failed")
				fmt.Println("Job ID:", jobErr.JobID)
				fmt.Println("Reason:", jobErr.Reason)
			} else {
				fmt.Println("Unexpected error:", err)
			}

			continue
		}

		fmt.Println("Job completed successfully")
	}
}

func findJob(registry map[int]Executable, id int) (Executable, error) {
	job, ok := registry[id]
	if !ok {
		return nil, fmt.Errorf("lookup id %d: %w", id, ErrJobNotFound)
	}
	return job, nil
}

func main() {
	email1 := &EmailJob{
		BaseJob: BaseJob{
			ID:    101,
			Owner: "Sai",
		},
		Recipient: "test@gmail.com",
		Subject:   "Welcome",
	}

	email2 := &EmailJob{
		BaseJob: BaseJob{
			ID:    102,
			Owner: "Ajay",
		},
		Subject: "Missing Recipient",
	}

	webhook1 := &WebhookJob{
		BaseJob: BaseJob{
			ID:    201,
			Owner: "Sai",
		},
		URL:     "https://example.com/hook",
		Retries: 3,
	}

	webhook2 := &WebhookJob{
		BaseJob: BaseJob{
			ID:    202,
			Owner: "Frank",
		},
		URL:     "https://example.com/fail",
		Retries: -1,
	}

	jobs := []Executable{email1, email2, webhook1, webhook2}
	RunAll(jobs)

	fmt.Println("\n--- Job Status After Execution ---")
	fmt.Println(email1.Info())
	fmt.Println(email2.Info())
	fmt.Println(webhook1.Info())
	fmt.Println(webhook2.Info())

	registry := map[int]Executable{
		email1.ID:   email1,
		email2.ID:   email2,
		webhook1.ID: webhook1,
		webhook2.ID: webhook2,
	}

	fmt.Println("\n--- Registry Lookups ---")
	for _, id := range []int{101, 999} {
		job, err := findJob(registry, id)
		if err != nil {
			if errors.Is(err, ErrJobNotFound) {
				fmt.Printf("ID %d not in registry (%v)\n", id, err)
			} else {
				fmt.Println("Lookup error:", err)
			}
			continue
		}
		fmt.Println("Found:", job)
	}
}
