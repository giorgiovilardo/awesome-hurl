GET http://localhost:8000/reflect?q=a%20query
x-some-header: 123 # add headers
[Query]
search: easier here, free urlencode
[Cookies]
sessionid: 1234

# POST http://localhost:8000/reflect
# [Form]
# name: Giorgio

# POST http://localhost:8000/reflect
# [Multipart]
# file: file,basic_syntax.hurl;
