import {
  AxiosError,
  AxiosInstance,
  AxiosRequestConfig,
  create,
  mergeConfig,
} from 'axios';
import { RerouteMoneyUtility } from './utility.ts';
import {
  Account,
  CollectionOrder,
  CollectionOrderResult,
  PaymentCredential,
  PaymentOrder,
  PaymentOrderResult,
  RerouteMoneyResponse,
} from './entity.ts';
import { DeepPartial } from 'es-toolkit/types';

export class RerouteMoneyClient {
  private readonly httpClient: AxiosInstance;

  public constructor(option: {
    _httpClient?: AxiosRequestConfig;
    userKey: {
      uniqueIdentifier: string;
      servicePrivateKey: string;
      platformPublicKey: string;
    };
    tenantMember: {
      uniqueIdentifier: string;
    };
  }) {
    this.httpClient = create(
      mergeConfig(
        {
          baseURL: 'https://access-point.reroute.money',
          headers: {
            'Content-Type': 'application/json',
          },
          transformRequest: [
            function (data) {
              // -
              const stringifiedData = JSON.stringify(data);
              // -
              RerouteMoneyUtility.signRequest({
                // -
                request: this,
                requestPayload: stringifiedData,
                requestTime: Date.now(),
                // -
                privateKeyUniqueIdentifier: option.userKey.uniqueIdentifier,
                actAs: option.tenantMember.uniqueIdentifier,
                privateKey: option.userKey.servicePrivateKey,
              });
              // -
              return stringifiedData;
            },
          ],
        },
        option._httpClient ?? {},
      ),
    );
  }

  public async call<T>(
    config: AxiosRequestConfig,
  ): Promise<RerouteMoneyResponse<T>> {
    return this.httpClient
      .request(config)
      .then((response) => {
        // -
        RerouteMoneyUtility.throwIfNotOk(response);
        // -
        return response.data;
      })
      .catch((error: unknown) => {
        // -
        if (error instanceof AxiosError) {
          RerouteMoneyUtility.throwIfNotOk(error.response);
        }
        // -
        throw error;
      });
  }

  public makePaymentOrder(data: DeepPartial<PaymentOrder>) {
    return this.call<PaymentOrderResult>({
      url: '/v2/payment-order',
      method: 'PUT',
      data,
    });
  }

  public makeCollectionOrder(data: DeepPartial<CollectionOrder>) {
    return this.call<CollectionOrderResult>({
      url: '/v2/collection-order',
      method: 'PUT',
      data,
    });
  }

  /**
   * 查询代付单 | `identifier` 为付款单号（响应顶层的 `uniqueIdentifier`, 即 `payment_orders` 行自己的 uuid）、
   * 流水号（`order.serialIdentity`）或商户外部单号（`order.externalIdentifier`）;
   * 订单层的 `order.uniqueIdentifier` 不参与匹配, 拿它查必然查空
   */
  public queryPaymentOrder(identifier: string) {
    return this.call<PaymentOrderResult>({
      // 路径参数直接拼进 url | 签名取的就是这份 url, 服务端验签用的 request.baseUrl 同样是含参数的完整路径
      url: `/v2/payment-order/${identifier}`,
      method: 'GET',
    });
  }

  /**
   * 查询代收单 | `identifier` 为收款单号（响应顶层的 `uniqueIdentifier`, 即 `collection_orders` 行自己的 uuid）、
   * 流水号（`order.serialIdentity`）或商户外部单号（`order.externalIdentifier`）;
   * 订单层的 `order.uniqueIdentifier` 不参与匹配
   */
  public queryCollectionOrder(identifier: string) {
    return this.call<CollectionOrderResult>({
      url: `/v2/collection-order/${identifier}`,
      method: 'GET',
    });
  }

  /**
   * 补录付款凭证（渠道补单）| `identifier` 与查单同口径：收款单号（响应顶层的 `uniqueIdentifier`, 即
   * `collection_orders` 行自己的 uuid）、流水号（`order.serialIdentity`）或商户外部单号（`order.externalIdentifier`）;
   * 订单层的 `order.uniqueIdentifier` 不参与匹配
   *
   * `paymentCredential` 两键去空白后必给其一, 图片只收 base64 data URL（服务端转存对象存储后落地址）;
   * 按键合并, 已登记的另一个键不会被抹掉。**只有处理中（`PROCESSING`）的代收单可补**, 其余状态回 422。
   *
   * 补单只把凭证推给渠道, 不当场出结论 | 渠道受理后单据仍以订单推送或查单为准,
   * 渠道明确拒绝或该渠道不支持补单时报错, 此时凭证已落库、可换一次凭证号重提
   *
   * 回包的 `data` 是空对象 | 本接口只报成没成, 凭证内容不对外回显
   */
  public supplyPaymentCredential(
    identifier: string,
    paymentCredential: PaymentCredential,
  ) {
    return this.call<PaymentCredential>({
      // 路径参数直接拼进 url | 签名取的就是这份 url, 服务端验签用的 request.baseUrl 同样是含参数的完整路径
      url: `/v2/collection-order/${identifier}`,
      method: 'PATCH',
      data: { paymentCredential },
    });
  }

  /** 列出账户 | 回签名 actAs 成员名下的户, 无需入参 */
  public queryAccounts() {
    return this.call<Account[]>({
      url: '/v2/account',
      method: 'GET',
    });
  }

  public getHTTPClient() {
    return this.httpClient;
  }
}
