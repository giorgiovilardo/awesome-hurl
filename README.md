# gohurl

A demo to help demonstrate [hurl](https://hurl.dev) capabilities.

Relevant command can be found in the `justfile,` with the dir they should be executed from if you don't want to use `just`. You need to build or run the api beforehand, so you need to have Go installed.

## Licenses

The software part of this project is licensed under the MIT license, which is provided in the [SW_LICENSE.md](SW_LICENSE.md) file.

The presentation and the workshop are licensed under licensed under a [Creative Commons Attribution-NonCommercial 4.0 International License][cc-by-nc], which is provided in the [PRESENTATION_LICENSE.md](PRESENTATION_LICENSE.md) file.

[![CC BY-NC 4.0][cc-by-nc-image]][cc-by-nc]

[cc-by-nc]: http://creativecommons.org/licenses/by-nc/4.0/
[cc-by-nc-image]: https://licensebuttons.net/l/by-nc/4.0/88x31.png

## Data structures

### Product

Id assigned by the system, never by the client.

```json
{
  "id": "an uuid",
  "name": "A book",
  "price": {
    "currency": "EUR",
    "amount": "10.34",
  }
}
```

### OrderLine

Composed of a Product, a quantity, and a derived price.
Price must be always calculated by the system, never by the user.

```json
{
  "product": {
    "id": "an uuid",
    "name": "A book",
    "price": {
      "currency": "EUR",
      "amount": "10.34",
    }
  },
  "quantity": 3,
  "price": {
    "currency": "EUR",
    "amount": "31.02",
  }
}
```

### Order

Composed of a list of OrderLines.
Final price is calculated by the system, never by the client.
Id and timestamps assigned by the system, never by the client.

```json
{
  "id": "an uuid",
  "items": [
    {
      "product": {
        "id": "an uuid",
        "name": "A book",
        "price": {
          "currency": "EUR",
          "amount": "10.34"
        }
      },
      "quantity": 3,
      "price": {
        "currency": "EUR",
        "amount": "31.02"
      }
    },
    {
      "product": {
        "id": "an uuid",
        "name": "iPhone",
        "price": {
          "currency": "EUR",
          "amount": "1000.00"
        }
      },
      "quantity": 1,
      "price": {
        "currency": "EUR",
        "amount": "1000.00"
      }
    }
  ],
  "total_price": {
    "currency": "EUR",
    "amount": "1031.02"
  },
  "ordered_at": "an isoformat timestamp"
}
```

## Endpoints

### `POST /auth`

Given a user and password, it will return a token that must be passed via the `Authorization` header, with a `Bearer` schema. Endpoints are not covered by authentication unless explicitly specified.

### `GET /order/{id}`

Given an order id, returns it.

### `GET /order`

Returns all order

### `POST /order` - authenticated

Given a list of OrderLines, register an order.
Returns the whole Order payload.
Sleeps for 2 seconds to simulate a slow environment.

### `GET /product/{id}`

Given a product id, returns it.

### `DELETE /product/{id}` - authenticated

Given a product id, deletes it.

### `GET /product`

List all products.

### `POST /product` - authenticated

Given a name and a price, adds a product.

### `/reflect`

Takes data from the request and returns it back.
Basically query params, headers, form data, post data, cookies.

### `/`

A simple HTML homepage.

## Starting Data

Data will always be stored in memory.

### Products

```csv
00c9d5b7-d67e-4781-9b30-9f8fa9433d93,A book,10.00,eur
27154a6b-6771-487e-9355-6f9b9a1bb2e6,Bluray reader,100.00,eur
436319bb-6f1a-4d0f-ae89-d538fce1f3df,Computer,3004.99,eur
cf979665-50ad-4455-94e8-af783c760380,Linux,0.01,eur
3edc6006-6643-4260-b195-11cd1b0a47d9,Watch,35.23,eur
```

### Order

An order with `A book`, a `Bluray reader` and a `Watch`.

## Demonstration of `hurl` features

In order of demonstration:

- CLI usage.
  - GETs products.
- Usage from a file
  - Shows a bit more hurlfile syntax (query params, cookie, formdata, etc.)
  - Uses the /reflect endpoint
  - Autosubmit of cookies
- Multiple requests in a single hurlfile
  - Status code assertions
  - Captures
  - Auths and adds a Product
- Assertions in depth
  - Auths, adds an order, fetches it, asserts the status code is ok, data is ok
  - Parsing timestamps
  - Asserting HTML
- Usage with envfiles/passing data from the CLI
  - Auths and stores into an envfile
- Test mode
  - `--very-verbose`
  - running in test mode
  - running in parallel
  - test report formats
- Tips and tricks
  - Tricks for auth, tokens, etc.
    - prefer `--secret`
  - `jq` superpowers
  - Supported editors
  - Known limitations: difficult to see the responses in the test html reports
  - be mindful of test ordering issues, race conditions issues
    - order via filenames, and beware of parallelization
    - use filesystem to group if needed, `mkdir` is free and does 90% of the job
