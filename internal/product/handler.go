package product

import (
	"net/http"
	"strconv"

	"github.com/CODECZERO/project1/internal/json"
	"github.com/go-chi/chi/v5"
)

type handler struct {
	service Service
}


func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())

	if err != nil {
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return 
	}

	json.Write(w, http.StatusOK, products)

}

func (h * handler) FindProudctById(w http.ResponseWriter,r *http.Request){
	id,err:=strconv.ParseInt(chi.URLParam(r,"id"),10,64)

	if err!=nil{
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return 
	}

	product,err:=h.service.FindProductById(r.Context(),id)

	if err!=nil{
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return
	}

	json.Write(w,http.StatusFound,product)
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request){

	
	var req CreateProductRequest
	
	if err :=json.ReadJSON(r,&req); err!=nil{
		http.Error(w,"Invaild JSON body",http.StatusBadRequest)
		return 
	}

	Create,err:= h.service.CreateProduct(r.Context(),req.IteamName,req.PriceInCenters,req.Quantity)

	if err!=nil{
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return
	}

	json.Write(w,http.StatusCreated,Create)
}
