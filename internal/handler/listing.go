package handler

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	httpx "github.com/srikanta0427/listing_app/internal/htttpx"
	// "github.com/srikanta0427/listing_app/internal/middleware"
)

type listings struct {
	Id string	`json:"id"`
	Title string	`json:"title"`
	Description string	`json:"description"`
	Price float64	`json:"price"`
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
				slog.Error("looping line 55", err)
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


func (lh ListingHandler) Create(w http.ResponseWriter, r *http.Request){

	
	ctx := r.Context()
	id:= ctx.Value("requestCTXId").(string)

	// to store the data 
	var reqListing CreateListing
	err := json.NewDecoder(r.Body).Decode(&reqListing)
	if err != nil{
		// httpx.Error(w,404,"decoder issue","err")
		// slog.Error("decoder issue","err")
		httpx.Error(w,http.StatusBadRequest,"ivalid body","err")
		return
	}

	if err := reqListing.Validate(); err != nil {
		httpx.Error(w,http.StatusBadRequest,err.Error(),"validation error")
		return
	}

	query := `INSERT INTO listings (id,title, description, price, city) VALUES($1,$2,$3,$4,$5) RETURNING id`
	// lh.db.Exec()
	row := lh.db.QueryRowContext(ctx,query,id,strings.TrimSpace(reqListing.Title), reqListing.Description, reqListing.Price, reqListing.City)

	// var rid string
	var out listings
	if err := row.Scan(&out.Id, ); err !=  nil{
		slog.Error(err.Error(), "reqID:",id)
		httpx.Error(w,http.StatusInternalServerError,"query error","err")
	}

	// json.NewEncoder(w).Encode(map[string]interface{}{
	// 	"id":out.Id,
	// 	"message":"Listing Created Suuccessfully",
	// })
	// w.Write([]byte())
	json.NewEncoder(w).Encode(out)

}