import { Currency } from './currency.ts';

/** 金额 | value 为最小币种单位（小数位由币种决定，用 `getCurrencyPrecision` 取：多数为分, VND/JPY 等无小数位, USDT 为 10^-6）, 下单时缺失一侧由服务端按命中汇率换算补齐（找不到汇率将报错） */
export type Amount = {
  currency: Currency;
  value?: number;
};

/**
 * 支付方式 | 移动钱包类支付渠道的品牌枚举, 取值须逐字精确（大小写敏感）;
 * 代收下单可指定, 服务端据此匹配渠道/产品支持的支付方式, 不传则不校验
 */
export type PaymentMethod = 'bKash' | 'Nagad' | 'JazzCash' | 'Easypaisa';

/**
 * 收款信息 | 与后端 ReceiptInformation 对齐：钱包给收款账号, 银行给账号/户名/收款行编码/开户行, 链上给链名/地址
 *
 * UPI 形态已弃用（2026-12-05）| 存量单据仍可读回, 新接入一律用 WALLET
 */
export type ReceiptInformation =
  | { type: 'UPI'; identifier: string } // @deprecated 已弃用, 新单收款方式用 WALLET
  | { type: 'WALLET'; accountNumber: string }
  | {
      type: 'BANK';
      accountNumber: string;
      payeeName: string;
      bankCode: string;
      bankName: string;
    }
  | { type: 'BLOCKCHAIN'; chain: 'TRON' | 'ETHEREUM'; address: string };

/** 当事人银行信息 | 渠道侧要的开户行、银行账号与卡号（YourPay 代收 bank_name / bank_account_number / bank_card_number） */
export type OrderPartyInformationBank = {
  /** 开户行名称 */
  name?: string;
  /** 银行账号 */
  accountNumber?: string;
  /** 银行卡号 */
  cardNumber?: string;
};

/**
 * 单据当事人信息 | `order.payer` / `order.payee` 两键共用的自定义身份信息, 全部可选。
 * 渠道适配器只使用随单实值, 必填缺项由 `requiredFields` 闸门拦在出站前;
 * 响应与订单推送不回显这两列, 也不参与幂等比较
 */
export type OrderPartyInformation = {
  /** 当事人终端 IP */
  ipAddress?: string;
  /** 实名姓名 */
  realName?: string;
  /** 手机号（带区号, 如 +66812345678） */
  phoneNumber?: string;
  /** 电子邮箱 */
  emailAddress?: string;
  /** 银行卡信息 */
  bank?: OrderPartyInformationBank;
};

/** 代付下单入参 | 付款/收款两侧币种必传, 金额至少一侧完整；收款信息必传（钱打给谁不能含糊, 且参与幂等比较） */
export type PaymentOrder = {
  order: {
    uniqueIdentifier: string;
    paymentAmount: Amount;
    receiptAmount: Amount;
    externalIdentifier: string;
    product: { type: string };
    callbackURL?: string;
    /** 付款方 | 自定义身份信息, 全部可选; 响应与推送不回显, 不参与幂等比较 */
    payer?: OrderPartyInformation;
    /** 收款方 | 与 payer 同形态; 代付收款账户的资金口径仍在 receiptInformation */
    payee?: OrderPartyInformation;
  };
  receiptInformation: ReceiptInformation;
};

/** 代收下单入参 | 付款/收款两侧币种必传, 金额至少一侧完整；代收无收款信息（钱收进来, 打给谁由付款方决定） */
export type CollectionOrder = {
  order: {
    uniqueIdentifier: string;
    paymentAmount: Amount;
    receiptAmount: Amount;
    externalIdentifier: string;
    product: { type: string };
    /** 支付方式 | 可选, 取值须逐字精确（如 `bKash`）; 给了服务端就按渠道/产品支持的支付方式校验, 没给不校验 */
    paymentMethod?: PaymentMethod;
    callbackURL?: string;
    /** 付款方 | 自定义身份信息, 全部可选; 渠道适配器优先用这里的值（YourPay 代收四键）, 响应与推送不回显, 不参与幂等比较 */
    payer?: OrderPartyInformation;
    /** 收款方 | 与 payer 同形态的自定义身份信息 */
    payee?: OrderPartyInformation;
  };
  /**
   * 商户回跳地址 | 付款人完成支付后应回去的页面, 可空;
   * 服务端原样下发渠道, 既不校验它属于哪个域名, 也不拼到 `redirectURL` 上
   *
   * 要导流请读 `redirectURL` | 响应与推送里的这一列当前回收银台地址, 自己登记的那份请商户侧留存
   */
  returnURL?: string;
};

/**
 * 付款凭证 | 代收侧付款人「已付款」的交易凭据, 补录凭证（渠道补单）的入参。
 * 两键去空白后**必给其一**, 都空按参数非法拒收
 */
export type PaymentCredential = {
  /** 交易凭证号 | 各渠道口径不同（UTR / TID / txn_id）, 填付款渠道给的那个号即可 */
  transactionIdentifier?: string;
  /**
   * 凭证原件图片 | 只收 base64 data URL（`data:image/png;base64,...`）, 服务端转存对象存储后落地址;
   * 外链地址直接拒收（未转存的链接随时失效）, 上限 14M 字符（解码后约 10MB）
   */
  originalImageURL?: string;
};

export type RerouteMoneyResponse<T> = {
  code: string;
  message?: string;
  data: T;
};

/** 单据种类 | 由服务端按产品形态推导 */
export type OrderType = 'PAYMENT' | 'COLLECTION';

/**
 * 订单状态 | `REJECTED` 是渠道驳回：代付单被下游渠道明确拒绝, 非终态, 不推订单推送,
 * 钱停在冻结桶等运营改派渠道或人工置失败, 商户只经查单看得到它。
 * `CANCELED` 是到点撤销：`cancelAt` 到点仍未落定的单由平台撤成终态, 会推订单推送。
 */
export type OrderStatus =
  | 'CREATED'
  | 'PROCESSING'
  | 'REJECTED'
  | 'SUCCEEDED'
  | 'FAILED'
  | 'CANCELED';

/**
 * 订单推送投递状态 | 平台把结论推给 `callbackURL` 的进度。
 * 建单登记了回调地址就是 `PENDING`（首推报文里带的也是它）, 投递结论落库后才转成 `SUCCEEDED`/`FAILED`。
 */
export type OrderCallbackStatus =
  | 'NOT_REQUIRED'
  | 'PENDING'
  | 'SUCCEEDED'
  | 'FAILED';

/** 金额 | 服务端回填后两侧都完整, value 为最小币种单位（小数位由币种决定, 见 `getCurrencyPrecision`） */
export type Money = {
  currency: Currency;
  value: number;
};

/**
 * 订单信息 | 只声明商户侧要消费的字段, 其余响应字段（渠道、费率、归属关系等）按未声明处理
 *
 * `serialIdentity` 是**流水号**（2026-11-21 起）：`RM` 开头定长 26 位, 平台给渠道下发的、
 * 回调定位的、商户查单用的都是它; 建单一次落定, 改派渠道不换号。此前的存量单没有这个字段。
 * `uniqueIdentifier` 是 `orders` 行自己的 uuid（纯内部标识）：存量单渠道侧登记的仍是它,
 * 但**查单接口不认它** —— 商户要存的是单据层的
 * `CollectionOrderResult.uniqueIdentifier` / `PaymentOrderResult.uniqueIdentifier` 或流水号。
 * 渠道单号（`internalIdentifier`）2026-11-05 起不再下发, 对账改走渠道侧账单或找运营
 */
export type OrderResult = {
  /** 流水号 | 对外统一单号（`RM` + 24 位数字）; 2026-11-21 前的存量单为空 */
  serialIdentity?: string;
  uniqueIdentifier: string;
  externalIdentifier: string;
  type: OrderType;
  status: OrderStatus;
  /** 支付方式 | 下单指定的那一笔原样回显, 没指定则为空 */
  paymentMethod?: PaymentMethod;
  /** 自动撤销时刻 | 到点仍未落定的单由平台撤成 `CANCELED`; 下单时定好, 改派渠道不重置 */
  cancelAt?: string;
  paymentAmount: Money;
  receiptAmount: Money;
  feeAmount?: Money;
  /** 产品 | `type` 是形态（如 `ONLINE_PAY`）, `name` 是展示名 */
  product?: { type: string; name?: string };
  callbackURL?: string;
  /** 订单推送投递状态 | 首推报文里带的是建单初值 `PENDING`, 投递结论落库后由后续推送或查单给出 */
  callbackStatus?: OrderCallbackStatus;
  createdAt: string;
  updatedAt: string;
};

/**
 * 代付单查询结果 | `uniqueIdentifier` 是 `payment_orders` 行自己的 uuid（付款单号）,
 * 查单接口按它、`order.serialIdentity`（流水号）或 `order.externalIdentifier`（商户外部单号）定位
 */
export type PaymentOrderResult = {
  uniqueIdentifier: string;
  order: OrderResult;
  /** 收款方式 | 服务端从收款信息推导 */
  type?: ReceiptInformation['type'];
  receiptInformation?: ReceiptInformation;
};

/**
 * 代收单查询结果 | `uniqueIdentifier` 是 `collection_orders` 行自己的 uuid（收款单号）,
 * 查单接口按它、`order.serialIdentity`（流水号）或 `order.externalIdentifier`（商户外部单号）定位
 */
export type CollectionOrderResult = {
  uniqueIdentifier: string;
  order: OrderResult;
  /**
   * 付款跳转地址 | 我方收银台地址（`{收银台基地址}/collection-order/{流水号}`）, 商户据此把付款人导过来; 流水号未生成则不下发
   *
   * 结果里的 `returnURL` 本类型刻意不声明 | 那一列历史上被回成了收银台地址, 语义不可信, 导流只认 `redirectURL`
   */
  redirectURL?: string;
};

/** 账户 | 请求方成员名下的余额户与保证金户, 余额为最小币种单位（小数位由币种决定） */
export type Account = {
  uniqueIdentifier: string;
  /** 账户归属 | 接入方只会拿到自己名下的户 */
  belongsTo: 'MERCHANT' | 'AGENT';
  /** 账户类型 | BALANCE = 可提现余额户, MARGIN = 保证金户 */
  type: 'BALANCE' | 'MARGIN';
  currency: Currency;
  availableBalance: number;
  frozenBalance: number;
};
