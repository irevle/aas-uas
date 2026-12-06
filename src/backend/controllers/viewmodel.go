package controllers

import (
	"time"

	"aas-uas/src/backend/models"
)

type genreView struct {
	ID   int64
	Name string
}

type productView struct {
	ID          int64
	Name        string
	Author      string
	Genres      []string
	Price       int64
	Stock       int
	Rating      float32
	Thumbnail   string
	Description string
}

type cartItemView struct {
	ProductID int64
	Name      string
	Stock     int
	Price     int64
	Qty       int
	Subtotal  int64
}

type orderView struct {
	ID            int64
	ProductID     int64
	BuyerName     string
	SellerName    string
	ProductName   string
	Items         int
	TotalPrice    int64
	Payment       string
	OrderType     string
	PayStatus     string
	PreorderState string
	CreatedAt     time.Time
	Reviewable    bool
	Reviewed      bool
}

type summaryView struct {
	TotalRevenue int64
	PaidOrders   int64
	WaitingCount int64
	TotalBooks   int64
	TotalUsers   int64
}

type userView struct {
	ID       int64
	Username string
	Email    string
	Role     string
}

// pageData dipakai bersama oleh semua halaman; field yang tidak relevan bernilai nol.
type pageData struct {
	Title     string
	ActiveNav string
	User      *models.User
	CartCount int

	// katalog
	Query    string
	Genre    string
	Genres   []genreView
	Products []productView

	// login
	Register bool
	Error    string

	// keranjang
	Items         []cartItemView
	Total         int64
	PaymentList   []string
	HasOutOfStock bool

	// pesanan / panel pegawai
	Orders       []orderView
	WaitingCount int

	// dashboard admin
	Summary summaryView
	Users   []userView
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func toGenreViews(list []models.Genre) []genreView {
	out := make([]genreView, 0, len(list))
	for _, g := range list {
		out = append(out, genreView{ID: g.ID, Name: derefString(g.Genre)})
	}
	return out
}

func toProductViews(list []models.ProductWithGenres) []productView {
	out := make([]productView, 0, len(list))
	for _, p := range list {
		out = append(out, productView{
			ID:          p.ID,
			Name:        p.Name,
			Author:      derefString(p.Author),
			Genres:      p.Genres,
			Price:       p.Price,
			Stock:       p.Stock,
			Rating:      p.Rating,
			Thumbnail:   derefString(p.Thumbnail),
			Description: derefString(p.Description),
		})
	}
	return out
}

func toProductViewsFromProducts(list []models.Product) []productView {
	out := make([]productView, 0, len(list))
	for _, p := range list {
		out = append(out, productView{
			ID:          p.ID,
			Name:        p.Name,
			Author:      derefString(p.Author),
			Price:       p.Price,
			Stock:       p.Stock,
			Rating:      p.Rating,
			Thumbnail:   derefString(p.Thumbnail),
			Description: derefString(p.Description),
		})
	}
	return out
}

func toOrderViews(list []models.OrderRecord) []orderView {
	out := make([]orderView, 0, len(list))
	for _, o := range list {
		orderType := "Langsung"
		state := "Done"
		if o.PreorderID != nil {
			orderType = "Preorder"
			if o.PreorderStatus == nil || *o.PreorderStatus == "" {
				state = "Waiting"
			} else {
				state = *o.PreorderStatus
			}
		}

		payment := o.Payment
		if payment == "" {
			payment = "-"
		}

		out = append(out, orderView{
			ID:            o.ID,
			ProductID:     o.ProductID,
			BuyerName:     o.BuyerName,
			SellerName:    o.SellerName,
			ProductName:   o.ProductName,
			Items:         o.Items,
			TotalPrice:    o.Price * int64(o.Items),
			Payment:       payment,
			OrderType:     orderType,
			PayStatus:     o.PayStatus,
			PreorderState: state,
			CreatedAt:     o.Timestamp,
			Reviewable:    o.PayStatus == "Paid" && state == "Done",
			Reviewed:      o.Reviewed,
		})
	}
	return out
}

func toUserViews(list []models.User) []userView {
	out := make([]userView, 0, len(list))
	for _, u := range list {
		out = append(out, userView{
			ID:       u.ID,
			Username: u.Username,
			Email:    derefString(u.Email),
			Role:     u.Role,
		})
	}
	return out
}
