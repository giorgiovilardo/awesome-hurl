POST http://localhost:8000/auth
{
    "username": "giorgio",
    "password": "password"
}
HTTP 200 # try with HTTP 201
[Captures]
auth_token: jsonpath "$.token"

# POST http://localhost:8000/reflect
# authorization: Bearer {{auth_token}}
# {"token": "{{auth_token}}"}

# POST http://localhost:8000/product
# {
#     "name": "Voxy Subscription",
#     "price": {
#         "currency": "USD",
#         "amount": "19.99"
#     }
# }
# HTTP 403
# [Asserts]
# # jsonpath "$.error" == "Foo required"
# jsonpath "$.error" == "Authentication required"

# POST http://localhost:8000/product
# authorization: Bearer {{auth_token}}
# {
#     "name": "Voxy Subscription",
#     "price": {
#         "currency": "USD",
#         "amount": "19.99"
#     }
# }
# HTTP 201
# [Asserts]
# header "Content-Type" == "application/json"
# jsonpath "$.id" exists
# jsonpath "$.name" == "Voxy Subscription"
# jsonpath "$.price.currency" == "USD"
# jsonpath "$.price.amount" == "19.99"
