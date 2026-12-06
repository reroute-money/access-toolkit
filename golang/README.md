# access-toolkit (Go)

Reroute Money 接入点 REST `/v2/*` 的 Go 客户端 | `typescript/` 版的同能力移植，只用标准库（`net/http` + `crypto/rsa`），无第三方依赖。

## 安装

```bash
go get github.com/reroute-money/access-toolkit/golang
```

module path 指向仓库的 `golang/` 子目录：Go 对 `github.com` 是硬编码解析（不会去问你自己域名的 `?go-get=1`），所以这条依赖本仓库是 **public** 的 `github.com/reroute-money/access-toolkit`，且本目录是仓库里唯一的 Go module（`typescript/` 不参与解析）。

发版打 tag 两种都行：优先带子目录前缀的 `golang/v0.1.0`（语义明确）；仓库级 `v0.1.0` 也有效，Go 在找不到前缀标签时回落到仓库级标签。首个标签 `golang/v0.0.1`（2026-10-22），当前最新 `golang/v0.1.0`（2026-12-06）——版本号口径是**逢 10 进 1**，`v0.0.9` 之后进位成 `v0.1.0` 而不是 `v0.0.10`。上面那条 `go get` 与 `@latest` 解析到最新标签，不再是从默认分支取的伪版本；想钉住版本就写 `go get github.com/reroute-money/access-toolkit/golang@v0.1.0`。

`v0.0.1` 里没有 `OrderResult.CancelAt`、`OrderResult.CallbackStatus` 和 `OrderStatusCanceled`——用这两个字段或要判撤销态请先升到 `v0.0.2`（旧版 json 解析会把未声明的列直接丢弃，不报错）。**`v0.0.3` 破坏性**：`OrderResult.InternalIdentifier` 已删除（渠道单号不再下发，读它的调用点会编译失败），响应里的产品层类型从 `Product` 换成 `OrderProduct`（`Type` + 展示名 `Name`；只读 `.Product.Type` 的代码不用改）。`v0.0.4` 非破坏：`OrderRequest` 新增 `Payer` / `Payee` 两键（同为 `*OrderPartyInformation`，字段全可选：`IPAddress` / `RealName` / `PhoneNumber`（带区号）/ `EmailAddress` / `Bank{ Name, CardNumber }`），适配器优先用带进来的值、缺项才按订单号造占位；响应与订单推送不回显这两列，也不参与幂等比较。**`v0.0.7` 有一处类型层破坏**：代收结果 `CollectionOrderResult` 与订单推送 `MerchantNotify` 不再声明 `ReturnURL`（报文里那一列服务端照发，只是结构体不接），付款跳转地址读 `RedirectURL`——我方收银台地址，按流水号现拼，流水号还没生成时整列不下发；下单入参 `ReturnURL` 不变。`v0.0.8`（2026-12-06）非破坏：`OrderRequest.PaymentMethod`（`PaymentMethodBKash` 等四值）与 `OrderResult.PaymentMethod` 回显，收款形态补 `NewWalletReceipt(accountNumber)`，`NewUPIReceipt` / `ReceiptTypeUPI` 转为弃用（仍可解析存量报文）。**`v0.0.9`（2026-12-06）非破坏**：新增代收付款凭证补单入口（`PATCH /v2/collection-order/{identifier}`），不过那一版的方法叫 `SupplyPaymentCredential` + `SupplyPaymentCredentialRequest`。**`v0.1.0`（2026-12-06，逢 10 进 1）改名**为 `RecoverCollectionOrder` 与 `PaymentCredential` / `RecoverCollectionOrderRequest`——与渠道适配器一侧的 `recoverCollectionOrder` 同名，服务端 REST 契约与报文没变（仍只带 `paymentCredential` 一键、`Data` 是空值），只有方法名与载荷类型名换掉；已缓存 `v0.0.9` 的模块撤不回，用新名请升 `@v0.1.0`。

**这个版本有一处不兼容改动**：`ReceiptInformation` 的收款行编码字段是 `BankCode`（原 `IndianFinancialSystemCode`，因该列印度填 IFSC、菲律宾填助记码、墨西哥填 SPEI 行号、巴基斯坦填银行码，改成通路中性的名字），升级时同步改调用点与 json 键名 `bankCode`。

点对点交付（离线、或商户不便访问 GitHub）仍可：

```bash
# 1) 直接给源码
go mod vendor    # 或打包本目录发给对方

# 2) 对方 go.mod 里指向本地 clone
replace github.com/reroute-money/access-toolkit/golang => ../access-toolkit/golang
```

## 用法

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	access "github.com/reroute-money/access-toolkit/golang"
)

func main() {
	client, err := access.NewClient(access.Config{
		// BaseURL 留空取 https://access-point.reroute.money
		BaseURL:      "https://access-point.reroute.money",
		UserKey:      access.UserKey{UniqueIdentifier: "...", ServicePrivateKey: "-----BEGIN RSA PRIVATE KEY-----\n..."},
		TenantMember: access.TenantMember{UniqueIdentifier: "..."},
	})
	if err != nil {
		log.Fatal(err)
	}

	// 代付下单 | 付款侧金额完整, 收款侧只给币种 → 服务端按命中汇率补齐
	value := int64(100)
	response, err := client.MakePaymentOrder(context.Background(), access.PaymentOrder{
		Order: access.OrderRequest{
			PaymentAmount:      access.Amount{Currency: access.CurrencyINR, Value: &value},
			ReceiptAmount:      access.Amount{Currency: access.CurrencyINR},
			ExternalIdentifier: "32730576-e8c8-415f-a648-9b1568f1e992",
			Product:            access.Product{Type: "ONLINE_PAY"},
		},
		ReceiptInformation: access.NewWalletReceipt("01712345678"),
	})
	if err != nil {
		// 业务失败（HTTP 200 但 code != OK）用 errors.As 取错误码
		var businessError *access.Error
		if errors.As(err, &businessError) {
			log.Fatalf("下单被拒 [%s] %s", businessError.Code, businessError.Message)
		}
		log.Fatal(err)
	}
	// -
	fmt.Println(response.Data.UniqueIdentifier, response.Data.Order.Status)
}
```

- 代收下单：`client.MakeCollectionOrder(ctx, access.CollectionOrder{Order: ...})`，无收款信息；`Order.PaymentMethod` 可选（`PaymentMethodBKash` / `PaymentMethodNagad` / `PaymentMethodJazzCash` / `PaymentMethodEasypaisa`，取值大小写逐字精确），给了服务端按渠道/产品支持的支付方式校验并原样回显，没给不校验。
- 收款方式：`ReceiptInformation` 主推 `WALLET`（`NewWalletReceipt(accountNumber)`，移动钱包账号）/ `BANK` / `BLOCKCHAIN`；`NewUPIReceipt` 与 `ReceiptTypeUPI` 已弃用（2026-12-05），存量单据仍可解析，新接入一律用 WALLET。
- 查询：`client.QueryPaymentOrder(ctx, identifier)` / `client.QueryCollectionOrder(ctx, identifier)`，`identifier` 为**单据号**（下单响应顶层的 `uniqueIdentifier`，即 `collection_orders` / `payment_orders` 行自己的 uuid）、**流水号**（`order.serialIdentity`）或商户外部单号（`order.externalIdentifier`），命中别人的单返回业务错；订单层的 `order.uniqueIdentifier` 不参与匹配，拿它查必然查空。
- 渠道补单（补录付款凭证）：`client.RecoverCollectionOrder(ctx, identifier, access.PaymentCredential{...})`，`identifier` 与查单同口径。两键去空白后必给其一，`OriginalImageURL` 只收 base64 data URL（服务端转存对象存储后落地址，外链地址拒收）；按键合并，已登记的另一个键不会被抹掉。**只有 `PROCESSING` 的代收单可补**，其余状态回 422 且凭证不落库。回包的 `Data` 是空值——本接口只报成没成，凭证内容不对外回显。补单只把凭证推给渠道，不当场出结论：受理后仍以订单推送或查单为准；渠道明确拒绝或该渠道不支持补单时报错，此时凭证已落库、可换一个凭证号重提。

```go
_, err = client.RecoverCollectionOrder(ctx, "96c89d4c-1111-4222-8333-444455556666", access.PaymentCredential{
	TransactionIdentifier: "UTR-1796540850349",
	OriginalImageURL:      "data:image/png;base64,iVBORw0KGgo=", // 只收 base64
})
```

- 账户：`client.QueryAccounts(ctx)` 列签名 `actAs` 成员名下的余额户与保证金户，无入参。
- 幂等：同一 `tenantMember` + `externalIdentifier` 重复下单复用库内单据；金额/收款信息/`returnURL` 不一致时报业务错（换了回跳地址就是另一笔导流口径，静默复用旧单会把付款人导回第一次登记的那个页面）。
- `/v2/*` 之外的端点用 `access.Call[T](ctx, client, method, path, payload)`（对应 TS 的 `client.call<T>()`）。
- 单号别混，对外认流水号：**流水号** `order.serialIdentity`（2026-11-21 起，`RM` 开头定长 26 位）是平台对外的统一单号，下发给渠道、回调定位、查单对账都用它，建单落定不换号；存量单没有该字段（`SerialIdentity` 解析为空串）。**单据号** `uniqueIdentifier`（响应顶层，代收是收款单号、代付是付款单号，查单接口认它，商户要存的、回调推送顶层带的都是它），`order.externalIdentifier` 是**商户自己的单号**（下单带进来，成员级唯一），`order.uniqueIdentifier` 是**订单号**（另一张表的号，纯内部标识，查单接口不认它，所以不要拿它去查单）。渠道给出的单号（`internalIdentifier`）**自 2026-11-05 起不再下发**，`OrderResult` 里已删掉这个字段，结构体恒为零值；要与渠道侧对账按渠道账单或找运营取号。
- 导流读 `RedirectURL`：代收响应与订单推送里的 `redirectURL` 是**我方收银台地址**（`{收银台基地址}/collection-order/{流水号}`），商户据此把付款人导过去；流水号还没生成时整列不下发。`returnURL` 只作为**下单入参**（付款完成后由收银台带着单号与状态跳回这里）——响应与推送里那一列回的不是登记值（历史上被回成收银台地址），语义不可信，所以 `CollectionOrderResult` 与 `MerchantNotify` 都不声明这个字段；登记的那份请商户侧自己留存。平台不校验登记值归属哪个域名；渠道回填的原始支付页只给我方收银台，不进商户报文。
- `order.CancelAt` 是**到点自动撤销的时刻**（下单时定好、改派渠道不重置，指针类型：这列没给就是 nil），到点仍停在 `CREATED` 的单由平台撤成 `CANCELED`，撤销同样推订单推送；`order.CallbackStatus` 是**我方推送的投递进度**（`NOT_REQUIRED`/`PENDING`/`SUCCEEDED`/`FAILED`，登记了回调地址建单就是 `PENDING`，首推报文里带的也是它），只说明通知发出去没有，交易结论以 `order.Status` 与查单为准。

## 订单推送验签（我方→商户）

单据进终态（`SUCCEEDED` / `FAILED` / `CANCELED`）时平台按 `order.callbackURL` 推一份**业务单据**给商户（代收推收款单、代付推付款单，订单信息包在 `order` 里，与查单响应同构），商户**必须先验签再落库**——回调路由对全网开放，谁都能构造一个 `status: SUCCEEDED` 的 POST。

```go
notify, err := access.ParseMerchantNotify(rawBody)  // 报文是业务单据，订单包在 order 里，不带 {code,data} 信封
if err != nil { /* ErrNotifyBodyInvalid */ }
// 商户定位自己那笔交易用 notify.Order.ExternalIdentifier，状态用 notify.Order.Status
// 顶层 notify.UniqueIdentifier 是单据号, 连同 notify.Order.SerialIdentity（流水号）都可以直接拿去 QueryCollectionOrder / QueryPaymentOrder 回查
```

err = access.VerifyMerchantNotify(platformPublicKeyPEM, access.NotifyVerification{
	// 关键：取下单时登记的 callbackURL 的 pathname，不是请求到达自己服务时的 URL.Path
	// 平台拼规范串用的就是它（new URL(callbackURL).pathname），挂在反代子路径下两者会错开
	CallbackPath:  u.Pathname,
	Authorization: request.Header.Get("Authorization"),
	Body:          rawBody, // 原始字节，先验签再解报文
})
```

- 规范串与出站请求签名同源（同一个 `signatureContent`），只是 `Act-As` 当前固定为 `-`、签名密钥换成平台的 `platformPrivateKey`；商户验签用的公钥就是下单鉴权时拿到的那把 `platformPublicKey`，无需新增密钥。
- 时间戳窗口默认 5 分钟（`DefaultNotifyMaxSkew`，与平台校验入站签名的窗口一致），可用 `NotifyVerification.MaxSkew` 调整；`Now` 留零值按当前时间判。
- 失败原因用 `errors.Is` 区分：`ErrSignatureInvalid`（伪造/报文被改/公钥配错）、`ErrSignatureExpired`、`ErrAuthorizationInvalid`、`ErrPublicKeyInvalid`、`ErrNotifyBodyInvalid`。
- 推送至少一次投递，重投次数用尽即放弃，商户要按 `notify.Order.ExternalIdentifier`（商户自己的单号）+ `notify.Order.Status` 幂等去重，并留主动查单（`QueryCollectionOrder` / `QueryPaymentOrder`，传推送顶层的单据号、`notify.Order.SerialIdentity`（流水号）或商户自己的外部单号，不要传 `notify.Order.UniqueIdentifier`）作掉单兜底。

## 鉴权：接口签名方法

规范串与后端 `IdentityVerificationUtility.buildSignatureContent` 逐字节一致：

```
{METHOD} {path}\r\n\r\nGeneration-Time: {毫秒时间戳}\r\nAct-As: {租户成员编号}[\r\n\r\n{请求体原始字节}]
```

- `path` 不含 host 与 query（带 query 时签名只取 `?` 之前，服务端验签同样只看 `request.baseUrl`），但**含路径参数**：查单签的是 `/v2/payment-order/{单号}` 整段。
- 请求体段仅带体时拼，且必须与实际发送字节一致 —— 所以客户端先 `json.Marshal` 再签名，发同一份字节。
- RSA-SHA512 + PKCS#1 v1.5，base64 后拼成：

```
Authorization: Signature usingKey=..&actAs=..&generationTime=..&requestSignature=..
```

服务端还校验 `generationTime` 与服务器时间相差 ≤5 分钟，本机时钟漂了会直接被拒。

## 与 typescript 版的差异

| 点 | typescript | golang |
|----|------------|--------|
| HTTP | axios + `transformRequest` 内签名 | `net/http`，先序列化再签名 |
| 可选金额 | `value?: number` | `Value *int64`（`nil` 即不下发该字段） |
| 收款信息 | 联合类型（`WALLET` / `BANK` / `BLOCKCHAIN`，`UPI` 已弃用） | 单结构体 + `NewWalletReceipt` / `NewBankReceipt` / `NewBlockchainReceipt` 构造（`NewUPIReceipt` 已弃用） |
| 下单入参 | `DeepPartial<T>` | 字段直接可选（`omitempty`） |
| 业务错误 | throw `RerouteMoneyException` | 返回 `*access.Error`（`Code` / `Message`），配 `errors.As` |
| 响应单据 | 复用请求类型 | `OrderResult`，只声明商户侧消费的字段，多余字段解析时忽略 |
| 币种 | 运行期引 `dinero.js/currencies`，`Currency` 由表派生，另导出 `CURRENCIES` / `getCurrencyPrecision` | 同一个包承诺零第三方依赖，所以 `currency.go` 把同一张表落成常量（167 个，与 TS 侧同源同序，手维护） |
| `platformPublicKey` | 传入但未使用，没有验签入口 | `Config` 里保留，由 `VerifyMerchantNotify` 消费 |
| 订单推送验签 | 无 | `VerifyMerchantNotify` + `ParseMerchantNotify` + `MerchantNotify` |

## 命令

```bash
go build ./...   # 编译
go vet ./...     # 静态检查
gofmt -l .       # 格式（无输出即已格式化）
go test ./...    # 测试
```

测试不依赖网络：`TestSignMatchesNode` / `TestAuthorizationHeaderMatchesNode` 拿 Node `createSign('sha512')` + `URLSearchParams` 的产出做基准值比对（RSA PKCS#1 v1.5 是确定性签名，可直接比字节）；`client_test.go` 里的假接入点按后端中间件口径重建规范串验签，覆盖请求体、签名参数、业务错误码与网关非 JSON 响应。
