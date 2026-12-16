module talabat/gateway

go 1.23

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/spf13/viper v1.19.0
	go.uber.org/zap v1.27.0
	google.golang.org/grpc v1.70.0
	talabat/common v0.0.0
	talabat/services/accountant v0.0.0
	talabat/services/admin v0.0.0
	talabat/services/analysis v0.0.0
	talabat/services/auth v0.0.0
	talabat/services/content v0.0.0
	talabat/services/crm v0.0.0
	talabat/services/customer v0.0.0
	talabat/services/department v0.0.0
	talabat/services/employee v0.0.0
	talabat/services/hr v0.0.0
	talabat/services/inventory v0.0.0
	talabat/services/payment v0.0.0
	talabat/services/product v0.0.0
	talabat/services/upload v0.0.0
	talabat/services/vendor v0.0.0
)

require (
	github.com/bytedance/sonic v1.11.6 // indirect
	github.com/bytedance/sonic/loader v0.1.1 // indirect
	github.com/cloudwego/base64x v0.1.4 // indirect
	github.com/cloudwego/iasm v0.2.0 // indirect
	github.com/fsnotify/fsnotify v1.7.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/gin-contrib/sse v0.1.0 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.20.0 // indirect
	github.com/goccy/go-json v0.10.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.2.2 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/hashicorp/hcl v1.0.0 // indirect
	github.com/improbable-eng/grpc-web v0.15.0 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/cpuid/v2 v2.2.7 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/magiconair/properties v1.8.7 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pelletier/go-toml/v2 v2.2.2 // indirect
	github.com/sagikazarmark/locafero v0.4.0 // indirect
	github.com/sagikazarmark/slog-shim v0.1.0 // indirect
	github.com/sourcegraph/conc v0.3.0 // indirect
	github.com/spf13/afero v1.11.0 // indirect
	github.com/spf13/cast v1.6.0 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/ugorji/go/codec v1.2.12 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	golang.org/x/arch v0.8.0 // indirect
	golang.org/x/crypto v0.30.0 // indirect
	golang.org/x/exp v0.0.0-20230905200255-921286631fa9 // indirect
	golang.org/x/net v0.32.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20241202173237-19429a94021a // indirect
	google.golang.org/protobuf v1.35.2 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace talabat/common => ../common

replace talabat/services/accountant => ../services/accountant

replace talabat/services/admin => ../services/admin

replace talabat/services/analysis => ../services/analysis

replace talabat/services/auth => ../services/auth

replace talabat/services/content => ../services/content

replace talabat/services/crm => ../services/crm

replace talabat/services/customer => ../services/customer

replace talabat/services/department => ../services/department

replace talabat/services/employee => ../services/employee

replace talabat/services/hr => ../services/hr

replace talabat/services/inventory => ../services/inventory

replace talabat/services/payment => ../services/payment

replace talabat/services/product => ../services/product

replace talabat/services/upload => ../services/upload

replace talabat/services/vendor => ../services/vendor
