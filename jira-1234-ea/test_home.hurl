GET http://localhost:8000/
HTTP 200
[Asserts]
header "Content-Type" == "text/html"
xpath "string(/html/head/title)" == "Awesome Hurl - API Demo Server"
xpath "string(//title)" contains "Awesome Hurl"
xpath "string(//title)" contains "API Demo Server"
xpath "string(//h1)" == "Welcome to Awesome Hurl"
xpath "count(//h1)" == 1
xpath "string(//h2)" == "Available Endpoints:"
xpath "count(//h2)" == 1
xpath "count(//ul/li)" == 9
xpath "count(//ul)" == 1
xpath "string(//li[1])" contains "GET /product - List all products"

xpath "count(//a)" == 1
xpath "string(//a)" == "hurl"
xpath "string(//a/@href)" == "https://hurl.dev"

xpath "string(//p)" contains "A demo API server for demonstrating"
xpath "string(//p)" contains "hurl capabilities"

xpath "boolean(//html)" == true
xpath "boolean(//head)" == true
xpath "boolean(//body)" == true
xpath "count(//p)" == 1

xpath "count(//script)" == 0
xpath "count(//style)" == 0
xpath "count(//img)" == 0
