package service

import (
	"context"
	"strings"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type ReportService struct {
	repo *repository.ReportRepository
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) GetSummary(ctx context.Context, from, to string, tzOffsetMin int) (*domain.ReportSummary, error) {
	fromTS, toTS, fromDate, toDate, err := ResolveDateWindow(from, to, tzOffsetMin)
	if err != nil {
		return nil, err
	}
	return s.repo.GetSummary(ctx, fromTS, toTS, fromDate, toDate, tzOffsetMin)
}

// ResolveDateWindow normalizes YYYY-MM-DD dates or RFC3339 timestamps into UTC [fromTS, toTS] + local [fromDate, toDate].
func ResolveDateWindow(from, to string, tzOffsetMin int) (fromTS, toTS, fromDate, toDate string, err error) {
	if tzOffsetMin < -720 || tzOffsetMin > 840 {
		tzOffsetMin = 0
	}
	loc := time.FixedZone("ClientTZ", tzOffsetMin*60)
	nowLocal := time.Now().In(loc)

	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)
	if from == "" {
		from = nowLocal.Format("2006-01-02")
	}
	if to == "" {
		to = nowLocal.Format("2006-01-02")
	}

	var startT, endT time.Time

	if strings.Contains(from, "T") {
		startT, err = time.Parse(time.RFC3339, from)
		if err != nil {
			return "", "", "", "", domain.ErrBadRequest("INVALID_FROM", "Format parameter 'from' tidak valid")
		}
		fromDate = startT.In(loc).Format("2006-01-02")
		fromTS = startT.UTC().Format(time.RFC3339)
	} else {
		d, parseErr := time.ParseInLocation("2006-01-02", from, loc)
		if parseErr != nil {
			return "", "", "", "", domain.ErrBadRequest("INVALID_FROM", "Format tanggal 'from' harus YYYY-MM-DD")
		}
		fromDate = from
		startT = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
		fromTS = startT.UTC().Format(time.RFC3339)
	}

	if strings.Contains(to, "T") {
		endT, err = time.Parse(time.RFC3339, to)
		if err != nil {
			return "", "", "", "", domain.ErrBadRequest("INVALID_TO", "Format parameter 'to' tidak valid")
		}
		toDate = endT.In(loc).Format("2006-01-02")
		toTS = endT.UTC().Format(time.RFC3339)
	} else {
		d, parseErr := time.ParseInLocation("2006-01-02", to, loc)
		if parseErr != nil {
			return "", "", "", "", domain.ErrBadRequest("INVALID_TO", "Format tanggal 'to' harus YYYY-MM-DD")
		}
		toDate = to
		endT = time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, loc)
		toTS = endT.UTC().Format(time.RFC3339)
	}

	if endT.Before(startT) {
		return "", "", "", "", domain.ErrBadRequest("INVALID_RANGE", "Tanggal akhir tidak boleh lebih kecil dari tanggal awal")
	}

	return fromTS, toTS, fromDate, toDate, nil
}
