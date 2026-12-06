package access

import "time"

// Amount 金额 | Value 为最小币种单位（小数位由币种本身决定：多数为分, VND/JPY 等无小数位, USDT 为 10^-6）
//
// 下单时缺失一侧（Value 为 nil）由服务端按命中汇率换算补齐, 找不到汇率会报错。
type Amount struct {
	// Currency 币种 | 必传
	Currency Currency `json:"currency"`
	// Value 金额 | 缺省时由服务端补齐
	Value *int64 `json:"value,omitempty"`
}

// ReceiptType 收款方式
type ReceiptType string

// 收款方式取值
const (
	// ReceiptTypeUPI UPI 按 VPA 直转
	//
	// Deprecated: 已弃用（2026-12-05）| 存量单据仍可读回, 新接入一律用 ReceiptTypeWALLET
	ReceiptTypeUPI ReceiptType = "UPI"
	// ReceiptTypeWALLET 钱包 | 按收款账号打款（bKash / Nagad / JazzCash / Easypaisa 这类移动钱包账户）
	ReceiptTypeWALLET     ReceiptType = "WALLET"
	ReceiptTypeBANK       ReceiptType = "BANK"
	ReceiptTypeBLOCKCHAIN ReceiptType = "BLOCKCHAIN"
)

// PaymentMethod 支付方式 | 移动钱包类支付渠道的品牌枚举, 取值须逐字精确（大小写敏感）
type PaymentMethod string

// 支付方式取值
const (
	PaymentMethodBKash     PaymentMethod = "bKash"
	PaymentMethodNagad     PaymentMethod = "Nagad"
	PaymentMethodJazzCash  PaymentMethod = "JazzCash"
	PaymentMethodEasypaisa PaymentMethod = "Easypaisa"
)

// Chain 链名 | 仅 BLOCKCHAIN 收款方式使用
type Chain string

// 链名取值
const (
	ChainTron     Chain = "TRON"
	ChainEthereum Chain = "ETHEREUM"
)

// ReceiptInformation 收款信息 | 后端是 UPI / WALLET / BANK / BLOCKCHAIN 四选一的联合类型（UPI 已弃用）,
// Go 侧摊平成一张 omitempty 全字段表, 序列化字节与联合类型一致。
//
// 优先用 NewWalletReceipt / NewBankReceipt / NewBlockchainReceipt 构造, 避免填出不合法组合。
type ReceiptInformation struct {
	// Type 收款方式 | 必传
	Type ReceiptType `json:"type"`
	// Identifier UPI VPA | type=UPI 时必填
	//
	// Deprecated: UPI 形态已弃用（2026-12-05）, 新单用 AccountNumber + type=WALLET
	Identifier string `json:"identifier,omitempty"`
	// AccountNumber 收款账号 | type=WALLET（移动钱包号）或 type=BANK（银行账号）时必填
	AccountNumber string `json:"accountNumber,omitempty"`
	// PayeeName 户名 | type=BANK 时必填
	PayeeName string `json:"payeeName,omitempty"`
	// BankCode 收款行编码 | type=BANK 时必填（印度 IFSC、菲律宾助记码、墨西哥 SPEI 行号、巴基斯坦联行号）
	BankCode string `json:"bankCode,omitempty"`
	// BankName 开户行 | type=BANK 时必填
	BankName string `json:"bankName,omitempty"`
	// Chain 链名 | type=BLOCKCHAIN 时必填
	Chain Chain `json:"chain,omitempty"`
	// Address 链上地址 | type=BLOCKCHAIN 时必填
	Address string `json:"address,omitempty"`
}

// NewUPIReceipt UPI 收款 | 只给 VPA
//
// Deprecated: UPI 形态已弃用（2026-12-05）, 新接入用 NewWalletReceipt
func NewUPIReceipt(identifier string) ReceiptInformation {
	return ReceiptInformation{Type: ReceiptTypeUPI, Identifier: identifier}
}

// NewWalletReceipt 钱包收款 | 移动钱包账户口径（bKash / Nagad / JazzCash / Easypaisa）, 只给收款账号
func NewWalletReceipt(accountNumber string) ReceiptInformation {
	return ReceiptInformation{Type: ReceiptTypeWALLET, AccountNumber: accountNumber}
}

// NewBankReceipt 银行收款 | 账号 / 户名 / 收款行编码 / 开户行
func NewBankReceipt(accountNumber, payeeName, bankCode, bankName string) ReceiptInformation {
	return ReceiptInformation{
		Type:          ReceiptTypeBANK,
		AccountNumber: accountNumber,
		PayeeName:     payeeName,
		BankCode:      bankCode,
		BankName:      bankName,
	}
}

// NewBlockchainReceipt 链上收款 | 链名 + 地址
func NewBlockchainReceipt(chain Chain, address string) ReceiptInformation {
	return ReceiptInformation{Type: ReceiptTypeBLOCKCHAIN, Chain: chain, Address: address}
}

// OrderPartyInformationBank 当事人银行信息 | 渠道侧要的开户行、银行账号与卡号（YourPay 代收 bank_name / bank_account_number / bank_card_number）
type OrderPartyInformationBank struct {
	// Name 开户行名称 | 可选
	Name string `json:"name,omitempty"`
	// AccountNumber 银行账号 | 可选
	AccountNumber string `json:"accountNumber,omitempty"`
	// CardNumber 银行卡号 | 可选
	CardNumber string `json:"cardNumber,omitempty"`
}

// OrderPartyInformation 单据当事人信息 | OrderRequest.Payer / OrderRequest.Payee 两键共用的自定义身份信息, 全部可选。
// 渠道适配器只使用随单实值, 必填缺项由 requiredFields 闸门拦在出站前; 响应与订单推送不回显这两列, 也不参与幂等比较。
// 字段全可选、没有不合法组合, 照 Product 的惯例不提供构造函数, 直接字面量构造。
type OrderPartyInformation struct {
	// IPAddress 当事人终端 IP | 可选
	IPAddress string `json:"ipAddress,omitempty"`
	// RealName 实名姓名 | 可选
	RealName string `json:"realName,omitempty"`
	// PhoneNumber 手机号 | 带区号, 如 +66812345678; 可选
	PhoneNumber string `json:"phoneNumber,omitempty"`
	// EmailAddress 电子邮箱 | 可选
	EmailAddress string `json:"emailAddress,omitempty"`
	// Bank 银行卡信息 | 可选
	Bank *OrderPartyInformationBank `json:"bank,omitempty"`
}

// Product 产品 | 下单只给类型, 具体产品由服务端按 (单据种类, 付款币种, 收款币种) 定位
type Product struct {
	// Type 产品类型 | 如 ONLINE_PAY / ONLINE_RECEIVE
	Type string `json:"type"`
}

// OrderProduct 响应里的产品 | 比下单那一份多带出展示名 Name; 产品关系没加载时这一层是空对象, 两个字段都是零值
type OrderProduct struct {
	// Type 产品类型 | 如 ONLINE_PAY / ONLINE_RECEIVE
	Type string `json:"type"`
	// Name 产品名 | 展示用
	Name string `json:"name,omitempty"`
}

// OrderRequest 订单公共入参 | 付款/收款两侧币种必传, 金额至少一侧完整
type OrderRequest struct {
	// UniqueIdentifier 平台单号 | 留空由服务端生成
	UniqueIdentifier string `json:"uniqueIdentifier,omitempty"`
	// PaymentAmount 付款金额 | 付款人实际支付的金额
	PaymentAmount Amount `json:"paymentAmount"`
	// ReceiptAmount 收款金额 | 收款侧最终到账金额
	ReceiptAmount Amount `json:"receiptAmount"`
	// ExternalIdentifier 外部单号 | 成员级唯一, 参与幂等比较
	ExternalIdentifier string `json:"externalIdentifier"`
	// Product 产品
	Product Product `json:"product"`
	// PaymentMethod 支付方式 | 可选：代收建单指定移动钱包品牌（取值须逐字精确）, 给了服务端按渠道/产品支持的支付方式校验, 没给不校验
	PaymentMethod PaymentMethod `json:"paymentMethod,omitempty"`
	// CallbackURL 回调地址 | 可空
	CallbackURL string `json:"callbackURL,omitempty"`
	// Payer 付款方 | 自定义身份信息, 全部可选; 渠道适配器优先用这里的值（YourPay 代收四键）, 响应与推送不回显, 不参与幂等比较
	Payer *OrderPartyInformation `json:"payer,omitempty"`
	// Payee 收款方 | 与 Payer 同形态; 代付收款账户的资金口径仍在 ReceiptInformation
	Payee *OrderPartyInformation `json:"payee,omitempty"`
}

// PaymentOrder 代付下单入参 | 收款信息必传（钱打给谁不能含糊, 且参与幂等比较）
type PaymentOrder struct {
	// Order 订单公共入参
	Order OrderRequest `json:"order"`
	// ReceiptInformation 收款信息
	ReceiptInformation ReceiptInformation `json:"receiptInformation"`
}

// CollectionOrder 代收下单入参 | 代收无收款信息（钱收进来, 打给谁由付款方决定）
type CollectionOrder struct {
	// Order 订单公共入参
	Order OrderRequest `json:"order"`
	// ReturnURL 商户回跳地址 | 付款人完成支付后应回去的页面, 可空;
	// 平台原样下发渠道, 既不校验它属于哪个域名, 也不拼到 redirectURL 上
	// 要导流请读 RedirectURL | 响应与推送里的这一列当前回收银台地址, 自己登记的那份请商户侧留存
	ReturnURL string `json:"returnURL,omitempty"`
}

// PaymentCredential 付款凭证 | 代收侧付款人「已付款」的交易凭据, 补录凭证（渠道补单）的入参;
// 两键去空白后必给其一, 都空按参数非法拒收
type PaymentCredential struct {
	// TransactionIdentifier 交易凭证号 | 各渠道口径不同（UTR / TID / txn_id）, 填付款渠道给的那个号即可
	TransactionIdentifier string `json:"transactionIdentifier,omitempty"`
	// OriginalImageURL 凭证原件图片 | 只收 base64 data URL（data:image/png;base64,...）,
	// 服务端转存对象存储后落地址; 外链地址直接拒收（未转存的链接随时失效）, 上限 14M 字符（解码后约 10MB）
	OriginalImageURL string `json:"originalImageURL,omitempty"`
}

// SupplyPaymentCredentialRequest 补录凭证报文 | 只收 PaymentCredential 这一键, 其余键服务端白名单丢弃
type SupplyPaymentCredentialRequest struct {
	// PaymentCredential 本次补录的凭证 | 按键合并, 已登记的另一个键不会被抹掉
	PaymentCredential PaymentCredential `json:"paymentCredential"`
}

// Money 金额 | 服务端回填后的金额, 两侧都完整
type Money struct {
	// Currency 币种
	Currency Currency `json:"currency"`
	// Value 最小币种单位 | 小数位由币种决定（多数为分, VND/JPY 无小数位, USDT 为 10^-6）
	Value int64 `json:"value"`
}

// OrderStatus 订单状态
type OrderStatus string

// 订单状态取值
const (
	OrderStatusCreated    OrderStatus = "CREATED"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	// OrderStatusRejected 渠道驳回 | 代付单被下游渠道明确拒绝，非终态：不推订单推送，钱停在冻结桶等运营改派渠道或人工置失败，只经查单可见
	OrderStatusRejected  OrderStatus = "REJECTED"
	OrderStatusSucceeded OrderStatus = "SUCCEEDED"
	OrderStatusFailed    OrderStatus = "FAILED"
	// OrderStatusCanceled 已撤销 | 终态：到 cancelAt 仍未落定的单由平台撤掉，会推订单推送；改派渠道不重置 cancelAt
	OrderStatusCanceled OrderStatus = "CANCELED"
)

// OrderCallbackStatus 订单推送的投递状态 | 平台侧把结论推给 callbackURL 的进度, 建单登记了地址就是 PENDING
type OrderCallbackStatus string

// 订单推送投递状态取值
const (
	// OrderCallbackStatusNotRequired 未登记回调地址 | 这笔单不会有订单推送, 结论只经查单可见
	OrderCallbackStatusNotRequired OrderCallbackStatus = "NOT_REQUIRED"
	// OrderCallbackStatusPending 待推送 | 建单初值, 以及每次推送失败后排重投期间的状态
	OrderCallbackStatusPending OrderCallbackStatus = "PENDING"
	// OrderCallbackStatusSucceeded 商户已收下并应答成功
	OrderCallbackStatusSucceeded OrderCallbackStatus = "SUCCEEDED"
	// OrderCallbackStatusFailed 重投次数用尽仍未推达 | 结论以查单为准, 也可请运营在后台补推
	OrderCallbackStatusFailed OrderCallbackStatus = "FAILED"
)

// OrderType 单据种类
type OrderType string

// 单据种类取值
const (
	OrderTypePayment    OrderType = "PAYMENT"
	OrderTypeCollection OrderType = "COLLECTION"
)

// OrderResult 服务端回填后的单据 | 只声明商户侧要消费的字段,
// 其余响应字段（渠道、费率、商户/代理关系等）解析时直接忽略。
// 渠道单号 internalIdentifier 自 2026-11-05 起不再下发, 对账改走渠道侧账单或找运营
type OrderResult struct {
	// SerialIdentity 流水号 | 2026-11-21 起 RM 开头定长 26 位的对外统一单号:
	// 平台给渠道下发的、回调定位的、商户查单用的都是它; 建单一次落定, 改派渠道不换号。
	// 此前的存量单没有这个字段, 解析为空串
	SerialIdentity string `json:"serialIdentity,omitempty"`
	// UniqueIdentifier 订单号 | orders 行自己的 uuid（纯内部标识）, 存量单渠道侧登记的仍是它;
	// 查单接口不认它, 商户要存的是单据层的 CollectionOrderResult.UniqueIdentifier / PaymentOrderResult.UniqueIdentifier 或流水号
	UniqueIdentifier string `json:"uniqueIdentifier"`
	// ExternalIdentifier 外部单号
	ExternalIdentifier string `json:"externalIdentifier"`
	// Type 单据种类 | 由服务端按产品形态推导
	Type OrderType `json:"type"`
	// Status 订单状态
	Status OrderStatus `json:"status"`
	// PaymentMethod 支付方式 | 下单指定的那一笔原样回显, 没指定则为空
	PaymentMethod PaymentMethod `json:"paymentMethod,omitempty"`
	// CancelAt 自动撤销时刻 | 到点仍未落定的单由平台撤成 CANCELED; 下单时定好, 改派渠道不重置
	CancelAt *time.Time `json:"cancelAt,omitempty"`
	// PaymentAmount 付款金额
	PaymentAmount *Money `json:"paymentAmount,omitempty"`
	// ReceiptAmount 收款金额
	ReceiptAmount *Money `json:"receiptAmount,omitempty"`
	// FeeAmount 手续费 | 按付款侧计
	FeeAmount *Money `json:"feeAmount,omitempty"`
	// Product 命中的产品 | 带 Type 与展示名 Name
	Product *OrderProduct `json:"product,omitempty"`
	// CallbackURL 本次交易实际使用的回调地址
	CallbackURL string `json:"callbackURL,omitempty"`
	// CallbackStatus 订单推送投递状态 | 首推报文里带的是建单初值 PENDING, 投递结论落库后由后续推送或查单给出
	CallbackStatus OrderCallbackStatus `json:"callbackStatus,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"createdAt"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}

// PaymentOrderResult 代付下单结果
type PaymentOrderResult struct {
	// UniqueIdentifier 付款单号 | payment_orders 行自己的 uuid, 查单接口认它（或 order.serialIdentity 流水号、order.externalIdentifier）
	UniqueIdentifier string `json:"uniqueIdentifier"`
	// Order 订单信息
	Order OrderResult `json:"order"`
	// Type 收款方式 | 服务端从收款信息推导, 便于按方式筛选
	Type ReceiptType `json:"type,omitempty"`
	// ReceiptInformation 收款信息回显
	ReceiptInformation *ReceiptInformation `json:"receiptInformation,omitempty"`
}

// CollectionOrderResult 代收下单结果
type CollectionOrderResult struct {
	// UniqueIdentifier 收款单号 | collection_orders 行自己的 uuid, 查单接口认它（或 order.serialIdentity 流水号、order.externalIdentifier）
	UniqueIdentifier string `json:"uniqueIdentifier"`
	// Order 订单信息
	Order OrderResult `json:"order"`
	// RedirectURL 付款跳转地址 | 我方收银台地址（{收银台基地址}/collection-order/{流水号}）, 商户据此把付款人导过来; 流水号未生成则不下发
	// 结果里的 returnURL 本结构刻意不声明 | 那一列历史上被回成了收银台地址, 语义不可信, 导流只认 RedirectURL
	RedirectURL string `json:"redirectURL,omitempty"`
}

// AccountBelongsTo 账户归属
type AccountBelongsTo string

// 账户归属取值
const (
	AccountBelongsToMerchant AccountBelongsTo = "MERCHANT"
	AccountBelongsToAgent    AccountBelongsTo = "AGENT"
)

// AccountType 账户类型
type AccountType string

// 账户类型取值
const (
	AccountTypeBalance AccountType = "BALANCE"
	AccountTypeMargin  AccountType = "MARGIN"
)

// Account 账户 | 查询按签名里的 actAs 定位成员, 只会回请求方名下的户; 余额为最小币种单位（小数位由币种决定）
type Account struct {
	// UniqueIdentifier 账户编号
	UniqueIdentifier string `json:"uniqueIdentifier"`
	// BelongsTo 账户归属
	BelongsTo AccountBelongsTo `json:"belongsTo"`
	// Type 账户类型 | BALANCE = 可提现余额户, MARGIN = 保证金户
	Type AccountType `json:"type"`
	// Currency 币种
	Currency Currency `json:"currency"`
	// AvailableBalance 可用余额
	AvailableBalance int64 `json:"availableBalance"`
	// FrozenBalance 冻结余额
	FrozenBalance int64 `json:"frozenBalance"`
}

// MerchantNotify 平台订单推送报文 | 我方→商户方向, 与 OrderCallbackService.buildMerchantNotifyBody
// 序列化出的业务单据对齐：代收推收款单、代付推付款单, 订单信息包在 Order 里,
// 形状与 `/v2/collection-order`、`/v2/payment-order` 的查单响应同构。
//
// 顶层 UniqueIdentifier 是单据那一行自己的编号（下单回显给商户、商户拿去查单的也是它）;
// 单据种类看 Order.Type, 别拿 Order.UniqueIdentifier 去查单——那是另一张表的号, 查单接口不认。
//
// 只声明商户要消费的字段, 其余（tenantMember、汇率等）解析时忽略; 平台侧已剔除 fees / feeGroups,
// 并把 channel 裁成只剩 name——人工通路拦下的那种单没有渠道, 报文里连 channel 这个键都没有。
// 报文不带 {code,data} 信封。
type MerchantNotify struct {
	// UniqueIdentifier 单据号 | 代收是收款单号、代付是付款单号, 与查单接口认的是同一个号
	UniqueIdentifier string `json:"uniqueIdentifier"`
	// Order 订单信息 | 种类、状态、金额、外部单号都在这一层
	Order OrderResult `json:"order"`
	// RedirectURL 付款跳转地址 | 仅代收单带, 我方收银台地址（按流水号现拼）, 商户据此导流
	// 报文里还有一列 returnURL 本结构刻意不声明 | 它历史上被回成收银台地址, 语义不可信, 导流只认 RedirectURL
	RedirectURL string `json:"redirectURL,omitempty"`
	// Type 收款方式 | 仅代付单带, 服务端从收款信息推导
	Type ReceiptType `json:"type,omitempty"`
	// ReceiptInformation 收款信息回显 | 仅代付单带
	ReceiptInformation *ReceiptInformation `json:"receiptInformation,omitempty"`
}

// Response 响应信封
type Response[T any] struct {
	// Code 业务码 | 成功为 CodeOK
	Code string `json:"code"`
	// Message 错误信息 | 成功时可空
	Message string `json:"message,omitempty"`
	// Data 业务数据
	Data T `json:"data"`
}

// Err 信封业务码检查 | 对应 TS 的 throwIfNotOk: HTTP 再好看的是 code, 非 OK 一律当失败
func (response *Response[T]) Err() error {
	if response.Code != CodeOK {
		return &Error{Code: response.Code, Message: response.Message}
	}
	return nil
}
