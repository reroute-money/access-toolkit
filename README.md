# access-toolkit

Reroute Money 接入点 REST `/v2/*` 的官方客户端 | 同一套签名鉴权与实体口径的两个语言实现，能力对齐。

| 目录 | 包名 | 技术栈 |
|------|------|--------|
| [`typescript/`](typescript) | `@reroute.money/access-toolkit` | Rslib 构建，运行时依赖 `axios` + `es-toolkit` + `dinero.js`（币种表），Node 22 |
| [`golang/`](golang) | `github.com/reroute-money/access-toolkit/golang` | 包名 `access`，只用标准库（`net/http` + `crypto/rsa`），Go 1.23 |

接入点默认地址 `https://access-point.reroute.money`，可用 `BaseURL` / `_httpClient.baseURL` 覆盖（测试环境、灰度域名）。

## 安装

Go 版直接可 `go get`（本仓库 public，module path 指向 `golang/` 子目录，最新标签 `golang/v0.1.0`）：

```bash
go get github.com/reroute-money/access-toolkit/golang          # 取最新标签
go get github.com/reroute-money/access-toolkit/golang@v0.1.0   # 钉版本
```

`v0.0.2`（2026-11-05）起 `OrderResult` 才带 `CancelAt`（到点自动撤销的时刻）与 `CallbackStatus`（订单推送的投递进度），`OrderStatus` 也才声明 `CANCELED`——`v0.0.1` 里这三个都没有，旧版会把它们解析丢弃。**`v0.0.3` 是破坏性版本**：`OrderResult` 删掉 `InternalIdentifier`（渠道单号自 2026-11-05 起不再下发），响应里的产品层从 `Product` 换成带 `Name` 的 `OrderProduct`（读 `.Product.Type` 的调用点不受影响）。`v0.0.4`（2026-11-17）非破坏：`OrderRequest` 新增当事人信息两键 `payer` / `payee`（同形态、字段全可选：`ipAddress` / `realName` / `phoneNumber`（带区号）/ `emailAddress` / `bank{ name, cardNumber }`），渠道适配器优先用商户带进来的值、缺项才按订单号造占位；响应与订单推送不回显这两列，也不参与幂等比较。npm 侧 `0.0.3` 没有单独发过，`0.0.2` 之后直接发 `0.0.4`，装到 `latest` 的商户会一次吃到上面两段口径。**`0.0.7`（2026-12-03）有一处类型层破坏**：代收结果类型 `CollectionOrderResult` 不再声明 `returnURL`（报文里那一列服务端照发，只是类型不接），付款跳转地址读 `redirectURL`——我方收银台地址，按流水号现拼，流水号还没生成时整列不下发；下单入参 `returnURL` 不变。`0.0.8`（2026-12-06）非破坏：代收建单 `order.paymentMethod` 与响应回显（`bKash` / `Nagad` / `JazzCash` / `Easypaisa`），收款形态补 `WALLET`（`accountNumber`），`UPI` 转为弃用（类型与解析保留，存量单照读）。**`0.0.9`（2026-12-06）非破坏**：新增代收付款凭证补录入口（打 `PATCH /v2/collection-order/{identifier}`），但那一版快照里的方法叫 TS `client.supplyPaymentCredential` / Go `client.SupplyPaymentCredential`。**`0.1.0`（2026-12-06，版本号口径「逢 10 进 1」：`0.0.x` 走到 9 之后进位成 `0.1.0`）把方法改成与渠道适配器同名**：TS `client.recoverCollectionOrder(identifier, paymentCredential)` / Go `client.RecoverCollectionOrder(ctx, identifier, access.PaymentCredential{...})`，载荷类型 `RecoverCollectionOrderRequest`。`v0.0.9` 的旧名在已缓存它的环境里撤不回，要按新名调用就直接升 `@v0.1.0`（`@latest` 亦指它）；npm 侧 TS 同批抬到 `0.1.0`。细节见「端点」与「关键语义」。

TypeScript 版已发布到 npm（`@reroute.money/access-toolkit`，`latest` 起 `0.0.1`）：

```bash
npm install @reroute.money/access-toolkit
```

`package.json` 的 `exports` 指向 `dist/`（ESM + CJS + `.d.ts`），运行时依赖 `axios`、`es-toolkit`、`dinero.js` 随之装好。要对源码或试未发布的改动，再按源码方式接：

```bash
git clone https://github.com/reroute-money/access-toolkit.git
cd access-toolkit/typescript && pnpm install && pnpm run build
npm install file:../access-toolkit/typescript   # 在商户项目里按路径引用
```

## 快速上手

### TypeScript

```ts
import { RerouteMoneyClient } from '@reroute.money/access-toolkit';

const client = new RerouteMoneyClient({
  userKey: {
    uniqueIdentifier: '<usingKey 编号>',
    servicePrivateKey: '-----BEGIN RSA PRIVATE KEY-----\n...',
    platformPublicKey: '-----BEGIN PUBLIC KEY-----\n...',
  },
  tenantMember: { uniqueIdentifier: '<租户成员编号>' },
});

const value = 100; // 最小币种单位（多数币种为分，VND/JPY 等无小数位，USDT 为 10^-6）
const response = await client.makePaymentOrder({
  order: {
    externalIdentifier: crypto.randomUUID(), // 商户单号 | 单据号与订单号都由服务端生成，请求里不用带
    paymentAmount: { currency: 'INR', value },
    receiptAmount: { currency: 'INR' }, // 只给币种 → 服务端按命中汇率补齐
    product: { type: 'ONLINE_PAY' },
  },
  receiptInformation: { type: 'WALLET', accountNumber: '01712345678' },
});

console.log(response.data.uniqueIdentifier, response.data.order.status);
```

业务失败（HTTP 200 但信封 `code !== 'OK'`）抛 `RerouteMoneyException`，`code` / `message` 在实例上。

### Go

```go
package main

import (
	"context"
	"errors"
	"log"

	access "github.com/reroute-money/access-toolkit/golang"
)

func main() {
	client, err := access.NewClient(access.Config{
		UserKey:      access.UserKey{UniqueIdentifier: "...", ServicePrivateKey: "-----BEGIN RSA PRIVATE KEY-----\n..."},
		TenantMember: access.TenantMember{UniqueIdentifier: "..."},
	})
	if err != nil {
		log.Fatal(err)
	}

	value := int64(100)
	response, err := client.MakePaymentOrder(context.Background(), access.PaymentOrder{
		Order: access.OrderRequest{
			PaymentAmount:      access.Amount{Currency: access.CurrencyINR, Value: &value},
			ReceiptAmount:      access.Amount{Currency: access.CurrencyINR},
			ExternalIdentifier: "...",
			Product:            access.Product{Type: "ONLINE_PAY"},
		},
		ReceiptInformation: access.NewWalletReceipt("01712345678"),
	})
	if err != nil {
		var businessError *access.Error
		if errors.As(err, &businessError) {
			log.Fatalf("下单被拒 [%s] %s", businessError.Code, businessError.Message)
		}
		log.Fatal(err)
	}
	_ = response
}
```

## 端点

| 方法 | TS | Go | 说明 |
|------|----|----|------|
| `PUT /v2/payment-order` | `makePaymentOrder` | `MakePaymentOrder` | 代付下单，收款信息必传（`ReceiptInformation`） |
| `PUT /v2/collection-order` | `makeCollectionOrder` | `MakeCollectionOrder` | 代收下单，无收款信息，可带 `returnURL` 与可选 `paymentMethod`（`bKash` / `Nagad` / `JazzCash` / `Easypaisa`，大小写逐字精确） |
| `GET /v2/payment-order/{identifier}` | `queryPaymentOrder` | `QueryPaymentOrder` | 查单，`identifier` 可传单据号（响应顶层 `uniqueIdentifier`）、流水号（`order.serialIdentity`）或商户外部单号；订单层的 `order.uniqueIdentifier` 不参与匹配 |
| `GET /v2/collection-order/{identifier}` | `queryCollectionOrder` | `QueryCollectionOrder` | 同上 |
| `PATCH /v2/collection-order/{identifier}` | `recoverCollectionOrder` | `RecoverCollectionOrder` | 补录付款凭证并推渠道补单，`identifier` 与查单同口径；`paymentCredential` 两键去空白后必给其一（图片只收 base64 data URL），**仅 `PROCESSING` 可补**（其余状态 422），回包 `data` 为空对象 |
| `GET /v2/account` | `queryAccounts` | `QueryAccounts` | 列签名 `actAs` 成员名下的余额户与保证金户，无入参 |
| `/v2/*` 之外的端点 | `call<T>(config)` | `access.Call[T](ctx, client, method, path, payload)` | 逃生入口，签名与解信封复用同一条链路 |

## 鉴权：接口签名

两个版本产出**逐字节一致**的规范串（与后端 `IdentityVerificationUtility.buildSignatureContent` 对齐）：

```
{METHOD} {path}\r\n\r\nGeneration-Time: {毫秒时间戳}\r\nAct-As: {租户成员编号}[\r\n\r\n{请求体原始字节}]
```

- `path` 不含 host 与 query，但**含路径参数**：查单签的是 `/v2/payment-order/{单号}` 整段。
- 请求体段只在带体时拼，且必须与实际发送字节一致 —— Go 侧先 `json.Marshal` 再签名，TS 侧在 `transformRequest` 里对同一份 `JSON.stringify` 结果签名。
- RSA-SHA512 + PKCS#1 v1.5，base64 后拼成请求头：

```
Authorization: Signature usingKey=..&actAs=..&generationTime=..&requestSignature=..
```

服务端还校验 `generationTime` 与服务器时间相差 ≤5 分钟，本机时钟漂了会直接被拒。

## 关键语义

- **单号别混，对外认流水号**：**流水号** `order.serialIdentity`（2026-11-21 起，`RM` 开头定长 26 位）是平台对外的统一单号——下发给渠道的号、回调定位的号、商户查单与对账用的都是它，建单一次落定、改派渠道不换号；此前的存量单没有这个字段，渠道侧登记的是订单 uuid。**单据号** `uniqueIdentifier` 在响应顶层（代收是收款单号、代付是付款单号，各是 `collection_orders` / `payment_orders` 行自己的 uuid）——查单接口认它，商户要存的、订单推送顶层带的都是它；`order.externalIdentifier` 是**商户自己的单号**（下单带进来，成员级唯一）；`order.uniqueIdentifier` 是**订单号**（`orders` 行自己的 uuid，纯内部标识，**查单接口不认它**，拿它去查必然查空）。渠道给出的单号（`internalIdentifier`）**自 2026-11-05 起不再下发**，响应与推送里都读不到；要与渠道侧对账，按渠道自己的账单或找运营取号。
- **导流读 `redirectURL`**：代收响应与订单推送里的 `redirectURL` 是**我方收银台地址**（`{收银台基地址}/collection-order/{流水号}`），商户据此把付款人导过去；这笔单的流水号还没生成时整列不下发。`returnURL` 只作为**下单入参**（付款完成后由收银台带着单号与状态跳回这里）——响应与推送里那一列回的不是登记值（历史上被回成收银台地址），语义不可信，所以两个 SDK 的结果类型都不声明它；登记的那份请商户侧自己留存。平台不校验登记值归属哪个域名；渠道回填的原始支付页只给我方收银台，不进商户报文。
- **币种**：全量开量，ISO 4217 三字码加链上出款用的 USDT 共 167 个，与后端 `Currency` 枚举同一张表（dinero.js 的 `currencies`）。TypeScript 版运行期直接引这张表，导出 `CURRENCIES` 与 `getCurrencyPrecision`（INR 2、VND 0、KWD 3、USDT 6）；Go 版没有标准库币种表，这个包又承诺零第三方依赖，所以同一张表以常量形式落在 `golang/currency.go`（手维护，与 TS 侧同源同序）。能不能换算成交另看该币种有没有配汇率与渠道。
- **金额**：两侧币种必传，至少一侧金额完整，缺失侧由服务端按命中汇率补齐（找不到汇率直接报错）。`value` 一律为最小币种单位，小数位由币种本身决定（多数为分，VND/JPY 等无小数位，USDT 为 10^-6）。
- **收款方式与支付方式**：代付 `ReceiptInformation` 主推 `WALLET` / `BANK` / `BLOCKCHAIN` 三档——`WALLET` 只带 `accountNumber`（移动钱包账号），`UPI`（`{ type: 'UPI', identifier }`）自 2026-12-05 起弃用，存量单据仍可解析，新接入一律用 `WALLET`。代收建单 `order.paymentMethod` 可选，取 `bKash` / `Nagad` / `JazzCash` / `Easypaisa` 四值之一（大小写逐字精确）：给了服务端就按渠道/产品支持的支付方式校验，查单与订单推送原样回显，没给则不校验。
- **凭证补录与渠道补单**：付款人线下转账、渠道单据里已扣款但我方仍停在 `PROCESSING` 时，用 `PATCH /v2/collection-order/{identifier}` 补一份付款凭证（`paymentCredential{transactionIdentifier, originalImageURL}`），平台落库后推给该单的渠道做补单。`identifier` 与查单同口径；两键去空白后**必给其一**，图片只收 base64 data URL（服务端转存对象存储后落地址，外链地址拒收，上限 14M 字符）；按键合并，重复提交不会抹掉已登记的另一个键。**只有 `PROCESSING` 的单可补**，未支付/已驳回/已终态一律 422 拒收且凭证不落库。**补单不当场出结论**——受理成功也不翻转状态，最终仍以订单推送或查单为准；渠道明确拒绝或该渠道不支持补单时报错，此时凭证已落库，可换个凭证号重提（渠道有次数额度，别拿空提交去烧）。回包的 `data` 是空对象，本接口只报成没成，凭证内容不对外回显。
- **幂等**：同一 `tenantMember` + `externalIdentifier` 重复下单复用库内单据；金额、收款信息、`returnURL` 不一致时报业务错——换了回跳地址就是另一笔导流口径，静默复用旧单会把付款人导回第一次登记的那个页面。
- **状态**：`order.status` 取 `CREATED` / `PROCESSING` / `REJECTED` / `SUCCEEDED` / `FAILED` / `CANCELED`，终态是 `SUCCEEDED`、`FAILED` 与 `CANCELED`。`REJECTED` 是渠道驳回（仅代付单）：下游渠道明确拒绝了这一轮出款，平台不动资金也不推订单推送，等运营换渠道改派或人工置失败——改派成功后同一张单会重新往前走到 `SUCCEEDED`，人工判失败才落 `FAILED`。商户看到 `REJECTED` 只当「本轮未走通」，别落终态：既不要结算退款，也不要换单号重下（同一 `externalIdentifier` 会被幂等复用回这张驳回单），继续查单等平台给最终结论。
- **到点自动撤销**：`order.cancelAt` 是平台给这笔单定的到期时刻（下单时定好，改派渠道不重置），到点仍停在 `CREATED` 的单由平台撤成 `CANCELED`，撤销同样会推订单推送。商户要盯的是这个时刻，别自己按「下单后 N 分钟」写死。
- **推送投不投得出去**：`order.callbackStatus` 取 `NOT_REQUIRED` / `PENDING` / `SUCCEEDED` / `FAILED`，是我方把结论推给 `callbackURL` 的投递进度。下单登记了回调地址就是 `PENDING`（**首推报文里带的也是 `PENDING`**，那一列的结论要等这次投递落库才翻转），重投次数用尽仍推不达才落 `FAILED`。它只说明「通知发出去了没有」，交易结论永远以 `order.status` 与查单为准，商户不必据此做任何资金动作。

## 订单推送验签（平台 → 商户）

单据进终态（`SUCCEEDED` / `FAILED` / `CANCELED`）时平台按 `order.callbackURL` 推一份**业务单据**（代收推收款单、代付推付款单，订单信息包在 `order` 里，形状与查单响应同构），商户**必须先验签再落库**——回调路由对全网开放，谁都能构造一个 `status: SUCCEEDED` 的 POST。

当前只有 Go 版提供入口（`ParseMerchantNotify` + `VerifyMerchantNotify`，规范串与出站签名同源，`Act-As` 固定为 `-`，密钥换成平台的 `platformPrivateKey`），细节见 [`golang/README.md`](golang/README.md)；TypeScript 版把 `platformPublicKey` 传进配置但暂无验签入口。

要点：验签用的路径取**下单时登记的 `callbackURL` 的 pathname**，不是请求到达自己服务时的 `URL.Path`（挂在反代子路径下两者会错开）；报文先拿原始字节验签再解析；推送为至少一次投递，商户要按 `order.externalIdentifier`（商户自己的单号）+ `order.status` 幂等去重，并留主动查单作掉单兜底——查单传的是推送顶层的**单据号**、`order.serialIdentity`（流水号）或自己的外部单号，**不是** `order.uniqueIdentifier`。

## 开发

```bash
# TypeScript（在 typescript/ 内）
pnpm install && pnpm run build   # rslib 出 ESM + CJS + d.ts
pnpm run test                    # rstest
pnpm run lint && pnpm run format

# Go（在 golang/ 内）
go build ./... && go vet ./... && go test ./...
gofmt -l .                       # 无输出即已格式化
```

Go 侧测试不依赖网络：`TestSignMatchesNode` / `TestAuthorizationHeaderMatchesNode` 拿 Node `createSign('sha512')` + `URLSearchParams` 的产出做基准值比对（RSA PKCS#1 v1.5 是确定性签名，可直接比字节）；`client_test.go` 里的假接入点按后端中间件口径重建规范串验签。TypeScript 侧 `tests/index.test.ts` 指向本地接入点 `127.0.0.1:4001`，需要起服务才能跑通。

两个版本的差异（可选金额表达、收款信息构造方式、错误消费方式、币种取值等）见 [`golang/README.md`](golang/README.md) 末尾的对照表。
