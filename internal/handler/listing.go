package handler

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	
	httpx "github.com/srikanta0427/listing_app/internal/htttpx"
)

type listings struct {
	Id string	`json:"id"`
	Title string	`json:"title"`
	Description string	`json:"description"`
	Price int	`json:"price"`
	City string	`json:"city"`
}

type ListingHandler struct{
	db *sql.DB
}

func NewListingHandler(db *sql.DB) *ListingHandler{
	return &ListingHandler{
		db: db,
	}
}

// get all data of listings table
func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {
	
	ctx := r.Context()
	id := ctx.Value("requestCTXId").(string)
	slog.Info("Request ID","id",id)


		// query for fetching data from listings table
		const query = `SELECT * FROM listings`
		rows, err := lh.db.QueryContext(ctx,query)
		if err != nil {
			// log.Printf("query %v", err)
			slog.Error("Query Execution Failed ", "error", err)
			http.Error(w, "Query Error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		listing := []listings{}
		for rows.Next(){
			var l listings
			if err := rows.Scan(&l.Id, &l.Title, &l.Description, &l.Price, &l.City); err != nil {
				// log.Printf("scan %v", err)
				slog.Error("looping line 46", err)
				httpx.Error(w, http.StatusInternalServerError, "internal error","500")
				return
			}
			listing = append(listing, l)
		}
		if err := rows.Err(); err != nil {
			slog.Error("rows error", err)
			httpx.Error(w, http.StatusInternalServerError, "internal error","500")
			return
		}
		w.Header().Set("Content_Type","application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(listing)
}

// delete listings table row by their uuid
func (lh ListingHandler) DeleteList(w http.ResponseWriter, r *http.Request)  {
	
		ctx := r.Context()
		

		// Implementation for deleting a listing
		// to get the id from the request, /{id}
		id := r.PathValue("id")
		_, err := lh.db.ExecContext(ctx,"DELETE FROM listings WHERE id = $1",id)
		if err != nil{
			// log.Printf("Query Error %v",err)
			slog.Error("Query Not Execute", "error", err)
			httpx.Error(w,http.StatusInternalServerError,"Query Error", "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		w.Write([]byte("Delete listing with id: " + id))
}
