API ENDPOINT:
METHOD GET : 
- /api/products?search=(name/sku)&page=(total page)&limit=(limit) :  Get All Product On DB
- /api/products/{id}/movements : Get History Product Movement
- /api/orders/{id} : Get Order Detail
METHOD POST
 - /api/products : Save New Product
    Payload {
        "sku": "",
        "name": "AA" ,
        "price": 0,
        "stock": 1,
        "active": true,
        "created_at" :"2026-11-06"
    }
    -/api/products/{id}/stock : Update The Product By ID
    Payload{
        "type":"in",
        "qty" :1
    }
    -/api/orders : Make Order 
    Payload {
        "customer":"Customer A",
        "items":[
            {
            "sku":"AA325235342",
            "qty":1
            }
        ]

    }
    -/api/orders/{id}/cancel : Cancel Order By ID


METHOD PUT :
 - api/product/{id} : Get Specific Product By ID
 

METHOD DELETE:
 - /api/products/{id} : Delete Product Base On ID(If have history cant be deleted)
 
How To Run On Local :
- go run .
Or If Use Docker
go compose up --build ( i didn't test it out cause my environemnt cant running docker but i crete the file for use)

Unit Test :
 Unit test in on folder Test with contain
 - env.test (for unit test load)
 - the repoorder unit test (order test and update stock)

Notes : 
 - I dont have enought time for create a frontend cause im still on working 8 - 5 but the next task i want to do is create a simple react file with typscript and integrate with it after that enhance some security using JWT on the API call so for now i only provide the backend sorry if not done at the frontend cause i on working


 .ENV Format:
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=test123
DB_NAME=erpdb
DB_SSLMODE=disable
