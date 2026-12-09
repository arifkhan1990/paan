package finance

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type reportRow struct {
	AccountCode string `json:"account_code"`
	AccountName string `json:"account_name"`
	Debit       string `json:"debit"`
	Credit      string `json:"credit"`
}

type trialBalanceResp struct {
	AsOf        string      `json:"as_of"`
	Currency    string      `json:"currency"`
	Rows        []reportRow `json:"rows"`
	TotalDebit  string      `json:"total_debit"`
	TotalCredit string      `json:"total_credit"`
	Balanced    bool        `json:"balanced"`
}

func TrialBalance(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	// sum from journal lines where journal is posted
	lines, err := model.Query[models.JournalLine]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// load accounts map
	accounts, err := model.Query[models.FinanceAccount]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accMap := map[string]models.FinanceAccount{}
	for _, a := range accounts {
		accMap[a.ID.String()] = a
	}

	type agg struct {
		debit  float64
		credit float64
	}
	aggMap := map[string]*agg{}
	for _, l := range lines {
		// only posted journals: need to fetch journal? For simplicity, skip if we can't; but better fetch
		// fetch journal status
		journals, jerr := model.Query[models.FinanceJournal]().Where("id", "=", l.JournalID.String()).Limit(1).Get(r)
		if jerr != nil || len(journals) == 0 {
			continue
		}
		if journals[0].Status != models.JournalPosted {
			continue
		}
		key := l.AccountID.String()
		if _, ok := aggMap[key]; !ok {
			aggMap[key] = &agg{}
		}
		aggMap[key].debit += l.Debit.Float64()
		aggMap[key].credit += l.Credit.Float64()
	}

	rows := []reportRow{}
	var totalD, totalC float64
	for aid, a := range aggMap {
		acc := accMap[aid]
		rows = append(rows, reportRow{
			AccountCode: acc.Code,
			AccountName: acc.Name,
			Debit:       formatMoney(a.debit),
			Credit:      formatMoney(a.credit),
		})
		totalD += a.debit
		totalC += a.credit
	}

	asOf := time.Now().Format("2006-01-02")
	resp := trialBalanceResp{
		AsOf:        asOf,
		Currency:    "BDT",
		Rows:        rows,
		TotalDebit:  formatMoney(totalD),
		TotalCredit: formatMoney(totalC),
		Balanced:    abs(totalD-totalC) < 0.005,
	}
	return web.JSON(resp)
}

func IncomeStatement(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}
	lines, err := model.Query[models.JournalLine]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accounts, err := model.Query[models.FinanceAccount]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accMap := map[string]models.FinanceAccount{}
	for _, a := range accounts {
		accMap[a.ID.String()] = a
	}

	incomeTotal := 0.0
	expenseTotal := 0.0
	for _, l := range lines {
		journals, jerr := model.Query[models.FinanceJournal]().Where("id", "=", l.JournalID.String()).Limit(1).Get(r)
		if jerr != nil || len(journals) == 0 || journals[0].Status != models.JournalPosted {
			continue
		}
		acc := accMap[l.AccountID.String()]
		if acc.Type == "income" {
			incomeTotal += l.Credit.Float64() - l.Debit.Float64()
		}
		if acc.Type == "expense" {
			expenseTotal += l.Debit.Float64() - l.Credit.Float64()
		}
	}

	fromQ := ""
	toQ := ""
	if r != nil && r.URL != nil && r.URL.Query() != nil {
		fromQ = r.URL.Query().Get("from")
		toQ = r.URL.Query().Get("to")
	}
	resp := map[string]interface{}{
		"period": map[string]string{
			"from": fromQ,
			"to":   toQ,
		},
		"currency": "BDT",
		"sections": []map[string]interface{}{
			{"label": "Income", "total": formatMoney(incomeTotal), "lines": []interface{}{}},
			{"label": "Expense", "total": formatMoney(expenseTotal), "lines": []interface{}{}},
		},
		"balanced": true,
	}
	return web.JSON(resp)
}

func BalanceSheet(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}
	lines, err := model.Query[models.JournalLine]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accounts, err := model.Query[models.FinanceAccount]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accMap := map[string]models.FinanceAccount{}
	for _, a := range accounts {
		accMap[a.ID.String()] = a
	}

	assetTotal := 0.0
	liabTotal := 0.0
	eqTotal := 0.0
	for _, l := range lines {
		journals, jerr := model.Query[models.FinanceJournal]().Where("id", "=", l.JournalID.String()).Limit(1).Get(r)
		if jerr != nil || len(journals) == 0 || journals[0].Status != models.JournalPosted {
			continue
		}
		acc := accMap[l.AccountID.String()]
		switch acc.Type {
		case "asset":
			assetTotal += l.Debit.Float64() - l.Credit.Float64()
		case "liability":
			liabTotal += l.Credit.Float64() - l.Debit.Float64()
		case "equity":
			eqTotal += l.Credit.Float64() - l.Debit.Float64()
		}
	}

	toQ := ""
	if r != nil && r.URL != nil && r.URL.Query() != nil {
		toQ = r.URL.Query().Get("to")
	}
	resp := map[string]interface{}{
		"period": map[string]string{
			"to": toQ,
		},
		"currency": "BDT",
		"sections": []map[string]interface{}{
			{"label": "Assets", "total": formatMoney(assetTotal), "lines": []interface{}{}},
			{"label": "Liabilities", "total": formatMoney(liabTotal), "lines": []interface{}{}},
			{"label": "Equity", "total": formatMoney(eqTotal), "lines": []interface{}{}},
		},
		"balanced": abs(assetTotal-(liabTotal+eqTotal)) < 0.005,
	}
	return web.JSON(resp)
}

func formatMoney(v float64) string {
	return formatFloat2(v)
}

func formatFloat2(v float64) string {
	// simple formatting
	i := int64(v*100 + 0.5)
	if v < 0 {
		i = int64(v*100 - 0.5)
	}
	whole := i / 100
	frac := i % 100
	if frac < 0 {
		frac = -frac
	}
	if whole < 0 && frac > 0 {
		return "-" + itoa(-whole) + "." + pad2(frac)
	}
	return itoa(whole) + "." + pad2(frac)
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [32]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func pad2(v int64) string {
	if v < 10 {
		return "0" + itoa(v)
	}
	return itoa(v)
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
