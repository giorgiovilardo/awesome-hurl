default:
    just --list

run:
    go run main.go

cliusage:
    echo "GET http://localhost:8000/product" | hurl

[working-directory: 'hurlfiles']
basic_syntax:
    hurl basic_syntax.hurl

[working-directory: 'hurlfiles']
cookie_jar:
    hurl cookie_jar.hurl

[working-directory: 'hurlfiles']
json_body:
    hurl json_body.hurl

[working-directory: 'hurlfiles']
forms:
    hurl forms.hurl

[working-directory: 'hurlfiles']
multipart:
    hurl multipart.hurl

[working-directory: 'hurlfiles']
auth_and_add:
    hurl auth_and_add_product.hurl

[working-directory: 'hurlfiles']
asserts_in_depth:
    hurl asserts_in_depth.hurl

[working-directory: 'hurlfiles']
assert_on_html:
    hurl asserts_on_html.hurl

[working-directory: 'hurlfiles']
envfile_usage:
    hurl --variables-file vars.env post_product.hurl

[working-directory: 'hurlfiles']
cli_var_usage:
    hurl --variable token=demo-token-123 \
    --variable product_name='A product' \
    --variable currency=EUR \
    --variable price=19.99 \
    post_product.hurl

[working-directory: 'jira-1234-ea']
secret_data:
    token=$(hurl token.hurl | jq -r .token) && hurl --very-verbose --secret token=$token test_post_order.hurl

[working-directory: 'jira-1234-ea']
token:
    hurl token.hurl | jq -r '"token=" + .token' > vars.env

[working-directory: 'jira-1234-ea']
ea:
    hurl \
    --test \
    --variables-file vars.env \
    --report-html html_report \
    --report-json json_report \
    --report-junit junit_report.xml \
    test_*.hurl

[working-directory: 'jira-1234-ea']
fresh-ea: clean ea

[working-directory: 'jira-1234-ea']
clean:
    rm -rf *_report*

build-all: build-mac-arm build-linux-arm build-linux-x64 build-windows-arm build-windows-x64

_ensure-bin-dir:
    mkdir -p bin

build-mac-arm: _ensure-bin-dir
    GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -trimpath -o bin/gohurl-darwin-arm64 main.go

build-linux-arm: _ensure-bin-dir
    GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -trimpath -o bin/gohurl-linux-arm64 main.go

build-linux-x64: _ensure-bin-dir
    GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o bin/gohurl-linux-amd64 main.go

build-windows-arm: _ensure-bin-dir
    GOOS=windows GOARCH=arm64 go build -ldflags="-s -w" -trimpath -o bin/gohurl-windows-arm64.exe main.go

build-windows-x64: _ensure-bin-dir
    GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o bin/gohurl-windows-amd64.exe main.go

clean-bin:
    rm -rf bin/

[working-directory: 'presentation']
build-presentation:
    marp presentation.md --theme rose-pine-moon.css
    marp presentation.md --theme rose-pine-moon.css --allow-local-files --pdf
