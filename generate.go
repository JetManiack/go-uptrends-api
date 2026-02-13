package uptrends

//go:generate docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli:latest generate -i https://api.uptrends.com/v4/swagger/v1/swagger.json -g go -o /local/ --skip-validate-spec --package-name=uptrends -p enumClassPrefix=true -p withGoMod=false
