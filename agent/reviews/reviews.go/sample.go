package bookstore

import (
	"fmt"
	"sync"
	"time"
)

type Review struct {
	ID        string    `json:"id"`
	ISBN      string    `json:"isbn"`
	Author    string    `json:"author"`
	Rating    int       `json:"rating"` // 1 to 5
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

type ReviewSummary struct {
	ISBN          string   `json:"isbn"`
	AverageRating float64  `json:"average_rating"`
	TotalReviews  int      `json:"total_reviews"`
	RecentComments []string `json:"recent_comments"`
}

type ReviewService struct {
	mu      sync.RWMutex
	reviews map[string][]Review
}

func NewReviewService() *ReviewService {
	rs := &ReviewService{reviews: make(map[string][]Review)}
	rs.seedData()
	return rs
}

func (rs *ReviewService) seedData() {
	rs.reviews["978-0134190440"] = []Review{
		{
			ID: "rev-101", ISBN: "978-0134190440", Author: "Alice", Rating: 5,
			Comment: "Best technical book for learning Go fundamentals and concurrency pattern details.",
			CreatedAt: time.Now().Add(-48 * time.Hour),
		},
		{
			ID: "rev-102", ISBN: "978-0134190440", Author: "Bob", Rating: 5,
			Comment: "Clear explanations of interfaces and goroutines.",
			CreatedAt: time.Now().Add(-24 * time.Hour),
		},
	}
}

func (rs *ReviewService) GetReviewsForISBN(isbn string) (*ReviewSummary, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	list, exists := rs.reviews[isbn]
	if !exists || len(list) == 0 {
		return nil, fmt.Errorf("no reviews found for ISBN %s", isbn)
	}

	var totalScore int
	var comments []string
	for _, r := range list {
		totalScore += r.Rating
		comments = append(comments, r.Comment)
	}

	avg := float64(totalScore) / float64(len(list))
	return &ReviewSummary{
		ISBN:          isbn,
		AverageRating: avg,
		TotalReviews:  len(list),
		RecentComments: comments,
	}, nil
}