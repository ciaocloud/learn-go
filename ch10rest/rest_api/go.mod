module example.com/xingw/rest_api

go 1.19

require (
	example.com/xingw/rest_db v0.1.1
	github.com/gorilla/mux v1.8.0
)

require github.com/lib/pq v1.10.7 // indirect

replace example.com/xingw/rest_db v0.1.1 => ../rest_db
