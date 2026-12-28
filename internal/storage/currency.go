package storage

import (
	"context"
	"database/sql"
	"errors"
	"exchange/internal/models"
)

var (
	ErrDB                        = errors.New("Ошибка БД")
	ErrCurrencyNotFound          = errors.New("Валюта не найдена")
	ErrPairIsExists              = errors.New("Валютная пара с таким кодом уже существует")
	ErrCurrencyDoesNotExists     = errors.New("Одна (или обе) валюта из валютной пары не существует в БД")
	ErrExchangeRateNotFound      = errors.New("Обменный курс для пары не найден")
	ErrCurrencyPairDoesNotExists = errors.New("Валютная пара отсутствует в базе данных")
	ErrNotFound                  = errors.New("Значение не найдено")
)

type CurrencyStore struct {
	db *sql.DB
}

func NewCurrencyStore(db *sql.DB) *CurrencyStore {
	return &CurrencyStore{db: db}
}

func (h *CurrencyStore) GetCurrencies(ctx context.Context) ([]models.Currency, error) {
	rows, err := h.db.QueryContext(ctx, "SELECT id, full_name, code, sign FROM Currencies")
	if err != nil {
		return nil, ErrDB
	}
	defer rows.Close()
	var currencies []models.Currency

	for rows.Next() {
		var c models.Currency
		if err := rows.Scan(&c.Id, &c.Name, &c.Code, &c.Sign); err != nil {
			return nil, ErrDB
		}
		currencies = append(currencies, c)
	}

	return currencies, rows.Err()
}

func (h *CurrencyStore) GetCurrency(ctx context.Context, code string) (*models.Currency, error) {
	row := h.db.QueryRowContext(ctx, "SELECT id, full_name, code, sign FROM Currencies WHERE code = ?", code)

	var c models.Currency
	if err := row.Scan(&c.Id, &c.Name, &c.Code, &c.Sign); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCurrencyNotFound
		}
		return nil, ErrDB
	}

	return &c, nil
}

func (h *CurrencyStore) CreateCurrency(ctx context.Context, name, code, sign string) (*models.Currency, error) {
	res, err := h.db.ExecContext(ctx, `
		INSERT INTO Currencies(full_name, code, sign)
		VALUES (?, ?, ?)
		`, name, code, sign)

	if err != nil {
		return nil, ErrDB
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, ErrDB
	}

	c := models.Currency{
		Id:   id,
		Name: name,
		Code: code,
		Sign: sign,
	}

	return &c, nil
}

func (h *CurrencyStore) GetExchangeRates(ctx context.Context) ([]models.ExchangeRate, error) {
	rows, err := h.db.QueryContext(ctx, `
	SELECT
		ex.id AS id,
		base.id AS base_id,
	    base.code AS base_code,
	    base.full_name AS base_name,
	    base.sign AS base_sign,
	    target.id AS target_id,
	    target.code AS target_code,
	    target.full_name AS target_name,
	    target.sign AS target_sign,
	    ex.rate AS rate
	FROM ExchangeRates AS ex
	JOIN Currencies AS base
		ON base.id = ex.base_currency_id
	JOIN Currencies AS target
		ON target.id = ex.target_currency_id;`,
	)

	if err != nil {
		return nil, ErrDB
	}
	defer rows.Close()

	var rates []models.ExchangeRate

	for rows.Next() {
		var rate models.ExchangeRate
		var baseCurrency models.Currency
		var targetCurrency models.Currency

		if err := rows.Scan(
			&rate.Id,
			&baseCurrency.Id,
			&baseCurrency.Code,
			&baseCurrency.Name,
			&baseCurrency.Sign,
			&targetCurrency.Id,
			&targetCurrency.Code,
			&targetCurrency.Name,
			&targetCurrency.Sign,
			&rate.Rate,
		); err != nil {
			return nil, ErrDB
		}
		rate.BaseCurrency = &baseCurrency
		rate.TargetCurrency = &targetCurrency
		rates = append(rates, rate)
	}

	return rates, rows.Err()
}

func (h *CurrencyStore) GetExchangeRate(ctx context.Context, baseCode, targetCode string) (*models.ExchangeRate, error) {
	row := h.db.QueryRowContext(ctx,
		`
		SELECT
			ex.id AS id,
			base.id,
			base.code,
			base.full_name,
			base.sign,
			target.id,
			target.code,
			target.full_name,
			target.sign,
			ex.rate AS rate
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = ? AND target.code = ?
		`, baseCode, targetCode,
	)

	var rate models.ExchangeRate
	var baseCurrency models.Currency
	var targetCurrency models.Currency

	if err := row.Scan(
		&rate.Id,
		&baseCurrency.Id,
		&baseCurrency.Code,
		&baseCurrency.Name,
		&baseCurrency.Sign,
		&targetCurrency.Id,
		&targetCurrency.Code,
		&targetCurrency.Name,
		&targetCurrency.Sign,
		&rate.Rate,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, ErrDB
	}
	rate.BaseCurrency = &baseCurrency
	rate.TargetCurrency = &targetCurrency

	return &rate, row.Err()
}

func (h *CurrencyStore) CreateExChangeRates(ctx context.Context, baseCode, targetCode string, rate float64) (*models.ExchangeRate, error) {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, ErrDB
	}
	defer tx.Rollback()

	rowPairIsExists := tx.QueryRowContext(ctx,
		`
		SELECT COUNT(*)
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = ? AND target.code = ?
		`, baseCode, targetCode,
	)
	var count int64

	if err := rowPairIsExists.Scan(&count); err != nil {
		return nil, ErrDB
	}

	if count > 0 {
		return nil, ErrPairIsExists
	}

	rowCurrencyIsExists := tx.QueryRowContext(ctx,
		`
			SELECT COUNT(*)
			FROM Currencies
			WHERE code = ? OR code = ?
			`, baseCode, targetCode,
	)
	if err := rowCurrencyIsExists.Scan(&count); err != nil {
		return nil, ErrDB
	}

	if count < 2 {
		return nil, ErrCurrencyDoesNotExists
	}

	res, err := tx.ExecContext(ctx, `INSERT INTO
		ExchangeRates(base_currency_id, target_currency_id, rate)
		VALUES((SELECT id FROM Currencies WHERE code = ?), (SELECT id FROM Currencies WHERE code = ?), ?) `,
		baseCode, targetCode, rate,
	)
	if err != nil {
		return nil, ErrDB
	}

	id, err := res.LastInsertId()

	if err != nil {
		return nil, ErrDB
	}

	var baseCurrency models.Currency
	bCurrencyRow := tx.QueryRowContext(ctx, `
		SELECT id, code, full_name, sign FROM Currencies
		WHERE code = ?
		`, baseCode)

	if err := bCurrencyRow.Scan(
		&baseCurrency.Id,
		&baseCurrency.Code,
		&baseCurrency.Name,
		&baseCurrency.Sign,
	); err != nil {
		return nil, ErrDB
	}

	var targetCurrency models.Currency
	tCurrencyRow := tx.QueryRowContext(ctx, `
		SELECT id, code, full_name, sign FROM Currencies
		WHERE code = ?
		`, targetCode)

	if err := tCurrencyRow.Scan(
		&targetCurrency.Id,
		&targetCurrency.Code,
		&targetCurrency.Name,
		&targetCurrency.Sign,
	); err != nil {
		return nil, ErrDB
	}

	if err := tx.Commit(); err != nil {
		return nil, ErrDB
	}

	exRate := models.ExchangeRate{
		Id:             id,
		BaseCurrency:   &baseCurrency,
		TargetCurrency: &targetCurrency,
		Rate:           rate,
	}
	return &exRate, nil
}

func (h *CurrencyStore) UpdateExChangeRates(ctx context.Context, baseCode, targetCode string, rate float64) (*models.ExchangeRate, error) {
	rowPairIsExists := h.db.QueryRowContext(ctx,
		`
		SELECT ex.id AS id
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = ? AND target.code = ?
		`, baseCode, targetCode,
	)
	var id int64

	if err := rowPairIsExists.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCurrencyPairDoesNotExists
		}
		return nil, ErrDB
	}

	res := h.db.QueryRowContext(ctx, `
		UPDATE ExchangeRates SET rate = ?
		WHERE id = ?
		RETURNING id, base_currency_id, target_currency_id, rate
		`, rate, id)

	var exRate models.ExchangeRate
	var baseId, targetId int64
	if err := res.Scan(&exRate.Id, &baseId, &targetId, &exRate.Rate); err != nil {
		return nil, ErrDB
	}

	var baseCurrency models.Currency
	bCurrencyRow := h.db.QueryRowContext(ctx, `
		SELECT id, code, full_name, sign FROM Currencies
		WHERE id = ?
		`, baseId)

	if err := bCurrencyRow.Scan(
		&baseCurrency.Id,
		&baseCurrency.Code,
		&baseCurrency.Name,
		&baseCurrency.Sign,
	); err != nil {
		return nil, ErrDB
	}

	var targetCurrency models.Currency
	tCurrencyRow := h.db.QueryRowContext(ctx, `
		SELECT id, code, full_name, sign FROM Currencies
		WHERE id = ?
		`, targetId)

	if err := tCurrencyRow.Scan(
		&targetCurrency.Id,
		&targetCurrency.Code,
		&targetCurrency.Name,
		&targetCurrency.Sign,
	); err != nil {
		return nil, ErrDB
	}
	exRate.BaseCurrency = &baseCurrency
	exRate.TargetCurrency = &targetCurrency
	return &exRate, nil
}

func (h *CurrencyStore) Exchange(ctx context.Context, baseCode, targetCode string) (float64, error) {
	// В таблице ExchangeRates существует валютная пара AB - берём её курс
	rowPairIsExists := h.db.QueryRowContext(ctx,
		`
		SELECT ex.rate AS rate
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = ? AND target.code = ?
		`, baseCode, targetCode,
	)

	var rate, rate2, rate3, rate4 float64

	err := rowPairIsExists.Scan(&rate)

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, ErrDB
		}
	}

	if err == nil {
		return rate, err
	}

	// В таблице ExchangeRates существует валютная пара BA - берем её курс, и считаем обратный, чтобы получить AB
	row1 := h.db.QueryRowContext(ctx,
		`
		SELECT ex.rate AS rate
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = ? AND target.code = ?
		`, targetCode, baseCode,
	)

	err = row1.Scan(&rate2)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, ErrDB
		}
	}

	if err == nil {
		return 1 / rate2, err
	}
	// В таблице ExchangeRates существуют валютные пары USD-A и USD-B - вычисляем из этих курсов курс AB

	row2 := h.db.QueryRowContext(ctx,
		`
		SELECT ex.rate AS rate
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = 'USD' AND target.code = ?
		`, baseCode,
	)
	err = row2.Scan(&rate3)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, ErrDB
		}
	}

	row3 := h.db.QueryRowContext(ctx,
		`
		SELECT ex.rate AS rate
		FROM ExchangeRates AS ex
		JOIN Currencies AS base ON base.id = ex.base_currency_id
		JOIN Currencies AS target ON target.id = ex.target_currency_id
		WHERE base.code = 'USD' AND target.code = ?
		`, targetCode,
	)
	err = row3.Scan(&rate4)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, ErrDB
		}
	}
	if err == nil {
		return rate3 / rate4, err
	}

	return 0, ErrExchangeRateNotFound
}
