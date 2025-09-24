---
marp: true
paginate: true
theme: rose-pine-moon
style: |
  .columns {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1rem;
  }
---

<!-- header: "" -->
# Awesome API Acceptance with `hurl`

Giorgio Vilardo
September 24, 2025

---

## Today's agenda

- What is `hurl` ?
- Core ideas
- `hurl` usage
- Test mode
- Tips & Tricks

---

<!-- header: "What is `hurl` ?" -->
## The quest for a HTTP client

The tendency for modern teams is to use visual HTTP clients, like Postman, Insomnia, Bruno, or the other 10.000 clones. Most of them suck, as they have barely readable config files, are paywalled, cannot be run anywhere else, and so on. Also, I am not interested in visual tools.

My workflows are heavily CLI based, as plain text and Unix philosophy still beat everything. But the CLI panorama is no less fragmented; `curl` is hard to use, `httpie` is slow, other tools are semi abandoned...there's no clear winner.

Enter `hurl`.

---

## What is `hurl`

From https://hurl.dev/ - Hurl is a command line tool that runs HTTP requests defined in a simple plain text format. (...) Hurl can run HTTP requests but can also be used to test HTTP responses.

And that's all. We write the requests we want to do in a plaintext file with a `.hurl` extension, aka hurlfile. We know plain text is bound to be a critical format in the future, due to pervasive LLM usages, so having everything recorded to a plain text, human readable file could make for a really nice experience...

It's also written in Rust, so it's very fast, is only a single native binary, no dependencies. I like fast software.

---

## What `hurl` is not

The reality is that it's really clunky to use `hurl` as a simple CLI HTTP client. It really prefers to be reading from a file. So `xh` or `httpie` are still the most ergonomic for me.

But it has strong points somewhere else; when you need _repeatability, history, chainability or easy data wrangling_ for your HTTP calls.

---

<!-- header: "Core ideas" -->
## So why use it?

API testing is very nice with `hurl`, due to its readable and versatile file format, nice report output, can be run in CI, can be run in parallel, and much more.

Its main competitor should be `newman` (a CLI Postman collection runner), but I find the Postman file format objectively worse, as it's difficult to edit manually or create from scratch without relying on the visual tool.

---

<!-- header: "`hurl` usage" -->
## Demo time!

We'll see a lot of CLI today!

---

## Basic CLI usage

```bash
echo "GET http://localhost:8000/product" | hurl
```

Ugly, but we can pipe to `jq` for sanity.

```bash
echo "GET http://localhost:8000/product" | hurl | jq '.[0]'
```

---

## Basic syntax of `.hurl` files

<div class="columns">
<div>

Pretty self explainatory syntax:

```hurl
GET http://localhost:8000/reflect?q=a%20query
x-some-header: 123 # add headers
[Query]
search: easier here, urlencodes for free
[Cookies]
sessionid: 1234
```

Has a automatically used cookie jar:

```hurl
GET http://localhost:8000/cookie

POST http://localhost:8000/reflect
```

</div>
<div>

Easy json body:

```hurl
POST http://localhost:8000/reflect
{"a": "body"}
```

Forms and multipart stuff:

```hurl
POST http://localhost:8000/reflect
[Form]
name: Giorgio
```

```hurl
POST http://localhost:8000/reflect
[Multipart]
file: file,somefile.txt;
```

</div>
</div>

---

## Multiple requests, status code, captures, assertions

<div class="columns">
<div>

```hurl
POST http://localhost:8000/auth
{
    "username": "giorgio",
    "password": "password"
}
HTTP 200 # try with HTTP 201!
[Captures]
auth_token: jsonpath "$.token"

POST http://localhost:8000/reflect
authorization: Bearer {{auth_token}}
{"token": "{{auth_token}}"}
```

Now swap the `/reflect` call with this ->

</div>
<div>

```hurl
POST http://localhost:8000/product
authorization: Bearer {{auth_token}}
{
    "name": "Voxy Subscription",
    "price": {
        "currency": "USD",
        "amount": "19.99"
    }
}
HTTP 201
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.name" == "Voxy Subscription"
jsonpath "$.price.amount" == "19.99"
```

</div>
</div>

---

## Assertions in depth

Imagine this call:

```hurl
POST http://localhost:8000/order
Authorization: Bearer {{auth_token}}
{
    "items": [
        {
            "product_id": "00c9d5b7-d67e-4781-9b30-9f8fa9433d93",
            "quantity": 2
        },
        {
            "product_id": "27154a6b-6771-487e-9355-6f9b9a1bb2e6",
            "quantity": 1
        }
    ]
}
```

---

## Assertions in depth

That produces this json:

```json
{
  "id": "62c4bec4-bffb-40a5-a41d-7607350d942e",
  "items": [
    {"product": {
      "id": "00c9d5b7-d67e-4781-9b30-9f8fa9433d93", "name": "A book", "price": {"currency": "EUR", "amount": "10.00"}
    }, "quantity": 2, "price": {"currency": "EUR", "amount": "20.00"}},
    {"product": {
      "id": "27154a6b-6771-487e-9355-6f9b9a1bb2e6", "name": "Bluray reader", "price": {"currency": "EUR", "amount": "100.00"}
    }, "quantity": 1, "price": {"currency": "EUR", "amount": "100.00"}}
  ],
  "total_price": {"currency": "EUR", "amount": "120.00"},
  "ordered_at": "2025-09-23T22:31:37Z"
}
```

We can do some pretty cool assertions...

---

## Assertions in depth

```hurl
POST http://localhost:8000/order
# ...our post
HTTP 201
[Captures]
order_id: jsonpath "$.id"
[Asserts]
jsonpath "$.id" exists  # is it there?
jsonpath "$.id" matches /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/
jsonpath "$.items" isCollection  # is it an array?
jsonpath "$.items" count == 2  # array has this count?
jsonpath "$.ordered_at" toDate "%+" format "%Y-%m" == "2025-09"  # parse a date
duration < 3000  # takes how much time?

# With the earlier captured data, we can use the get detail to verify data is correct
GET http://localhost:8000/order/{{order_id}}
HTTP 200
[Asserts]
jsonpath "$.id" == "{{order_id}}"
```

---

## Assertion in depth

We can also assert on plain HTML with xpath syntax.

```hurl
GET http://localhost:8000/
HTTP 200
[Asserts]
header "Content-Type" == "text/html"
xpath "string(/html/head/title)" == "Awesome Hurl - API Demo Server"
xpath "string(//title)" contains "Awesome Hurl"
xpath "count(//ul/li)" == 9
xpath "string(//li[1])" contains "GET /product - List all products"
xpath "string(//a/@href)" == "https://hurl.dev"
xpath "boolean(//body)" == true
xpath "count(//script)" == 0
```

---

## Passing variables from the outside

With the power of templates and variables at our fingertips, we now need some ways to pass them into the context. There are 4 ways: via cli flag, via variable file, via environment variables, via options, to accomodate for most use cases, CI included.

```hurl
POST http://localhost:8000/product
authorization: Bearer {{token}}
{
    "name": "{{product_name}}",
    "price": {"currency": "{{currency}}", "amount": "{{price}}"}
}
HTTP 201
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.name" == {{product_name}}
jsonpath "$.price.currency" == "{{currency}}"
jsonpath "$.price.amount" == "{{price}}"
```

---

<div class="columns">
<div>

.env file:

```sh
# vars.env
token=demo-token-123
product_name=A product
currency=EUR
price=19.99
```

```bash
hurl --variables-file vars.env post_product.hurl
```

CLI flags:

```bash
hurl --secret token=demo-token-123 \
     --variable product_name='A product' \
     --variable currency=EUR \
     --variable price=19.99 \
     post_product.hurl
```

`--secret` is for stuff we don't want to appear in reports

</div>
<div>

Env vars:

```bash
HURL_token=demo-token-123 \
HURL_product_name='A product' \
HURL_currency=EUR \
HURL_price=19.99 \
hurl post_product.hurl
```

Options are useful only if you do set variables in the first request and you do more than one, declared with a block like this:

```hurl
[Options]
variable: token=demo-token-123 redacted
variable: currency=EUR
# etc., notice redacted for the secret
```

</div>
</div>

---

<!-- header: "Test mode" -->
## Test mode

Given some hurl files, we can run them in test mode, which will offer the option of producing reports. The html one is pretty interesting, specially for performance testing.

```bash
hurl \
--test \  # enables test mode
--variables-file vars.env \
--report-html html_report \  # report in html
--report-json json_report \  # report in json, mostly to see the responses
--report-junit junit_report.xml \  # junit compatible xml for usage in CI
test_*.hurl  # just a naming scheme
```

---

## Test mode - some other flags

We could also add a `--verbose` or `--very-verbose` flag for more data.

A run can be parallelized via the `--jobs num` flag. The unit of parallelization is the file, so a single file will not benefit from parallelization. Beware of data races and tests that rely on the state of the db! The files will be executed in alphabetical order, so keep your data changes at the end, or sort by using the filesystem (`test_01_get...`). Another good idea is to use a simple `mkdir` for grouping.

---

<!-- header: "Tips & tricks" -->
## Tips & tricks

- Pipe into `jq` often when working via CLI
- Use a supported editor/LSP: there are many (VSCode, Zed, Jetbrains, Neovim...)
- `hurl` also installs a `hurlfmt` command for linting your files
- Avoid env files if you need to publish test reports, use the `--secret` flag
