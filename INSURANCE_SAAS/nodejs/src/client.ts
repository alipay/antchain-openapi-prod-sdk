// This file is auto-generated, don't edit it
import AntchainUtil from '@antchain/alipay-util';
import Util, * as $Util from '@alicloud/tea-util';
import RPCUtil from '@alicloud/rpc-util';
import { Readable } from 'stream';
import * as $tea from '@alicloud/tea-typescript';

/**
 * @remarks
 * Model for initing client
 */
export class Config extends $tea.Model {
  /**
   * @remarks
   * accesskey id
   */
  accessKeyId?: string;
  /**
   * @remarks
   * accesskey secret
   */
  accessKeySecret?: string;
  /**
   * @remarks
   * security token
   */
  securityToken?: string;
  /**
   * @remarks
   * http protocol
   * 
   * @example
   * http
   */
  protocol?: string;
  /**
   * @remarks
   * read timeout
   * 
   * @example
   * 10
   */
  readTimeout?: number;
  /**
   * @remarks
   * connect timeout
   * 
   * @example
   * 10
   */
  connectTimeout?: number;
  /**
   * @remarks
   * http proxy
   * 
   * @example
   * http://localhost
   */
  httpProxy?: string;
  /**
   * @remarks
   * https proxy
   * 
   * @example
   * https://localhost
   */
  httpsProxy?: string;
  /**
   * @remarks
   * endpoint
   * 
   * @example
   * cs.aliyuncs.com
   */
  endpoint?: string;
  /**
   * @remarks
   * proxy white list
   * 
   * @example
   * http://localhost
   */
  noProxy?: string;
  /**
   * @remarks
   * max idle conns
   * 
   * @example
   * 3
   */
  maxIdleConns?: number;
  /**
   * @remarks
   * user agent
   * 
   * @example
   * Alibabacloud/1
   */
  userAgent?: string;
  /**
   * @remarks
   * socks5 proxy
   */
  socks5Proxy?: string;
  /**
   * @remarks
   * socks5 network
   * 
   * @example
   * TCP
   */
  socks5NetWork?: string;
  /**
   * @remarks
   * 长链接最大空闲时长
   */
  maxIdleTimeMillis?: number;
  /**
   * @remarks
   * 长链接最大连接时长
   */
  keepAliveDurationMillis?: number;
  /**
   * @remarks
   * 最大连接数（长链接最大总数）
   */
  maxRequests?: number;
  /**
   * @remarks
   * 每个目标主机的最大连接数（分主机域名的长链接最大总数
   */
  maxRequestsPerHost?: number;
  static names(): { [key: string]: string } {
    return {
      accessKeyId: 'accessKeyId',
      accessKeySecret: 'accessKeySecret',
      securityToken: 'securityToken',
      protocol: 'protocol',
      readTimeout: 'readTimeout',
      connectTimeout: 'connectTimeout',
      httpProxy: 'httpProxy',
      httpsProxy: 'httpsProxy',
      endpoint: 'endpoint',
      noProxy: 'noProxy',
      maxIdleConns: 'maxIdleConns',
      userAgent: 'userAgent',
      socks5Proxy: 'socks5Proxy',
      socks5NetWork: 'socks5NetWork',
      maxIdleTimeMillis: 'maxIdleTimeMillis',
      keepAliveDurationMillis: 'keepAliveDurationMillis',
      maxRequests: 'maxRequests',
      maxRequestsPerHost: 'maxRequestsPerHost',
    };
  }

  static types(): { [key: string]: any } {
    return {
      accessKeyId: 'string',
      accessKeySecret: 'string',
      securityToken: 'string',
      protocol: 'string',
      readTimeout: 'number',
      connectTimeout: 'number',
      httpProxy: 'string',
      httpsProxy: 'string',
      endpoint: 'string',
      noProxy: 'string',
      maxIdleConns: 'number',
      userAgent: 'string',
      socks5Proxy: 'string',
      socks5NetWork: 'string',
      maxIdleTimeMillis: 'number',
      keepAliveDurationMillis: 'number',
      maxRequests: 'number',
      maxRequestsPerHost: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 转化数据条目
export class ConversionDataDTO extends $tea.Model {
  // 转化目标类型
  /**
   * @example
   * FORMBOOK
   */
  conversionType: string;
  // 目标转化量
  /**
   * @example
   * 100
   */
  conversionCount: number;
  static names(): { [key: string]: string } {
    return {
      conversionType: 'conversion_type',
      conversionCount: 'conversion_count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      conversionType: 'string',
      conversionCount: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 文件结构
export class FileNode extends $tea.Model {
  // 可访问的文件链接
  /**
   * @example
   * http://xxxx
   */
  url: string;
  // 文件名
  /**
   * @example
   * xxxxx.pdf
   */
  name: string;
  static names(): { [key: string]: string } {
    return {
      url: 'url',
      name: 'name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      url: 'string',
      name: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 线索明细
export class LifeLeadItem extends $tea.Model {
  // 统一线索ID，批内不可重复
  /**
   * @example
   * 20261214xxxxxxxxxxx
   */
  leadId: string;
  // 加密后的用户标识
  /**
   * @example
   * xxxx
   */
  encryptedUserId: string;
  // 外呼任务ID。蚂蚁据此映射「加V链路」
  /**
   * @example
   * xxxx
   */
  taskId: string;
  // 单条扩展字段（JSON 字符串）
  /**
   * @example
   * {}
   */
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      leadId: 'lead_id',
      encryptedUserId: 'encrypted_user_id',
      taskId: 'task_id',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      leadId: 'string',
      encryptedUserId: 'string',
      taskId: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 媒体统计数据条目
export class StatisticalDataDTO extends $tea.Model {
  // 项目标识
  /**
   * @example
   * 2026072000000138312001
   */
  project: string;
  // 统计维度id
  /**
   * @example
   * 2026072000000138312001
   */
  dimensionId: string;
  // 时间维度
  /**
   * @example
   * hour
   */
  timePeriod: string;
  // 开始时间
  /**
   * @example
   * yyyy-MM-dd HH:mm
   */
  startTime: string;
  // 结束时间
  /**
   * @example
   * yyyy-MM-dd HH:mm
   */
  endTime: string;
  // 花费金额
  /**
   * @example
   * 6666.66
   */
  costMoney: string;
  // 曝光量
  /**
   * @example
   * 100
   */
  mediaImpressionCount: number;
  // 点击量
  /**
   * @example
   * 100
   */
  mediaClickCount: number;
  // 目标转化量相关数据
  /**
   * @example
   * undefined
   */
  conversionDataList: ConversionDataDTO[];
  static names(): { [key: string]: string } {
    return {
      project: 'project',
      dimensionId: 'dimension_id',
      timePeriod: 'time_period',
      startTime: 'start_time',
      endTime: 'end_time',
      costMoney: 'cost_money',
      mediaImpressionCount: 'media_impression_count',
      mediaClickCount: 'media_click_count',
      conversionDataList: 'conversion_data_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      project: 'string',
      dimensionId: 'string',
      timePeriod: 'string',
      startTime: 'string',
      endTime: 'string',
      costMoney: 'string',
      mediaImpressionCount: 'number',
      mediaClickCount: 'number',
      conversionDataList: { 'type': 'array', 'itemType': ConversionDataDTO },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 被保人
export class Insured extends $tea.Model {
  // 被保人名称
  /**
   * @example
   * 李四
   */
  insuredName: string;
  // 被保人证件类型
  /**
   * @example
   * 01--居民身份证、03--营业执照
   */
  insuredCardType: string;
  // 被保人证件号码
  /**
   * @example
   * 123456789
   */
  insuredCardCode: string;
  // 被保人联系方式
  /**
   * @example
   * 123456789
   */
  insuredContactInfo?: string;
  static names(): { [key: string]: string } {
    return {
      insuredName: 'insured_name',
      insuredCardType: 'insured_card_type',
      insuredCardCode: 'insured_card_code',
      insuredContactInfo: 'insured_contact_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      insuredName: 'string',
      insuredCardType: 'string',
      insuredCardCode: 'string',
      insuredContactInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 投保人
export class Applicant extends $tea.Model {
  // 投保人名称
  /**
   * @example
   * 李三
   */
  applicantName: string;
  // 投保人证件类型
  /**
   * @example
   * 01--居民身份证、03--营业执照
   */
  applicantCardType: string;
  // 投保人证件号码
  /**
   * @example
   * xxxxxx
   */
  applicantCardCode: string;
  // 投保人联系方式
  /**
   * @example
   * 123456789
   */
  applicantContactInfo?: string;
  static names(): { [key: string]: string } {
    return {
      applicantName: 'applicant_name',
      applicantCardType: 'applicant_card_type',
      applicantCardCode: 'applicant_card_code',
      applicantContactInfo: 'applicant_contact_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      applicantName: 'string',
      applicantCardType: 'string',
      applicantCardCode: 'string',
      applicantContactInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 委托险种信息
export class EntrustGuaranteeProduct extends $tea.Model {
  // 保障失效时间
  /**
   * @example
   * 1733711492119
   */
  guaranteeExpiryDate: number;
  // 保障生效时间
  /**
   * @example
   * 1733711492119
   */
  guaranteeEffectiveDate: number;
  // 保险等待期结束时间
  /**
   * @example
   * 1733711492119
   */
  waitingPeriodDeadLine?: number;
  // 保单号
  /**
   * @example
   * xxxxx
   */
  policyNo?: string;
  // 平台定义产品码值
  /**
   * @example
   * 平台定义产品码值
   */
  guaranteeProductCode?: string;
  // 保险公司的产品code
  /**
   * @example
   * 保险公司的产品code
   */
  insuranceProductCode?: string;
  // 保险公司的产品描述
  /**
   * @example
   * 保险公司的产品描述
   */
  insuranceProductName?: string;
  static names(): { [key: string]: string } {
    return {
      guaranteeExpiryDate: 'guarantee_expiry_date',
      guaranteeEffectiveDate: 'guarantee_effective_date',
      waitingPeriodDeadLine: 'waiting_period_dead_line',
      policyNo: 'policy_no',
      guaranteeProductCode: 'guarantee_product_code',
      insuranceProductCode: 'insurance_product_code',
      insuranceProductName: 'insurance_product_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      guaranteeExpiryDate: 'number',
      guaranteeEffectiveDate: 'number',
      waitingPeriodDeadLine: 'number',
      policyNo: 'string',
      guaranteeProductCode: 'string',
      insuranceProductCode: 'string',
      insuranceProductName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 实时营销人群
export class RealtimeMktAudience extends $tea.Model {
  // 加密用户标识
  /**
   * @example
   * xxxxx
   */
  encryptedUserId: string;
  // 扩展信息
  /**
   * @example
   * {}
   */
  extInfo: string;
  static names(): { [key: string]: string } {
    return {
      encryptedUserId: 'encrypted_user_id',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      encryptedUserId: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 键值对
export class XNameValuePair extends $tea.Model {
  // 键名
  /**
   * @example
   * key
   */
  name: string;
  // 键值
  /**
   * @example
   * value
   */
  value: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      value: 'value',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      value: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasButleragentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品编码
  productCode: string;
  // 请求唯一标识
  requestId: string;
  // 客户唯一标识
  customerId: string;
  // 查询会话起始时间
  startTime: string;
  // 查询会话结束时间
  endTime: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      customerId: 'customer_id',
      startTime: 'start_time',
      endTime: 'end_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      customerId: 'string',
      startTime: 'string',
      endTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasButleragentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetAasButleragentPlanurlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品编码
  productCode: string;
  // 业务请求唯一标识
  requestId: string;
  // 方案唯一标识
  planNo: string;
  // 生成计划书时的用户唯一标识
  customerId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      planNo: 'plan_no',
      customerId: 'customer_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      planNo: 'string',
      customerId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetAasButleragentPlanurlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 业务参数，json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetAasButleragentChaturlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求唯一流水号
  requestId: string;
  // 您方待认证信息
  customerAuthInfo: string;
  // 产品编码
  productCode: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      customerAuthInfo: 'customer_auth_info',
      productCode: 'product_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      customerAuthInfo: 'string',
      productCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetAasButleragentChaturlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 业务返回参数，json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktLiveeffectRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一；若重复，则更新原数据；
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 营销模式
  // LIVE_STREAMING("直播")
  // ADVERTISING_TRAFFIC（"广告投流")
  marketingMode: string;
  // 加密类型：MD5，32位[小]
  encryptionType?: string;
  // 加密用户标识
  encryptedUserId?: string;
  // 事件完成时间（yyyy-MM-dd HH:mm:ss）
  eventTime: string;
  // 节点类型
  nodeType: string;
  // 节点详细信息
  nodeInfo?: string;
  // 只需要传输母链
  landingPageUrl: string;
  // N	点击 ID，来自落地页 URL、小程序 path 的埋点
  clickId?: string;
  // 产品 ID-固定参数，与商品详情页的 H5 进行绑定
  // 或者通过埋点数据获取
  productId?: string;
  // 用户 IP
  ip?: string;
  // ua
  ua?: string;
  // 直播间号 - 动参，每日直播时添加至 URL
  liveRoomId?: string;
  // 直播间开播时间 - 动参（yyyy-MM-dd HH:mm:ss）
  liveStartTime?: string;
  // 扩展字段
  extInfo?: string;
  // 直播间开播场次-动参，每日每场直播时添加至 URl（唯一ID 生成规则：直播间 ID 后两位+开播时间的年（后两位）月日时分
  // 举例：若直播间 ID 为 kxz123456，开播时间为 2026-06-18 17：22，此时唯一 ID 为：562606181722
  // ）
  liveSessionId?: string;
  // 媒体渠道
  marketingChannel?: string;
  // 256	rta追踪 ID
  rtaTraceId?: string;
  // rta 实验 ID
  rtaExpId?: string;
  // RTB追踪ID
  rtbTraceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      marketingMode: 'marketing_mode',
      encryptionType: 'encryption_type',
      encryptedUserId: 'encrypted_user_id',
      eventTime: 'event_time',
      nodeType: 'node_type',
      nodeInfo: 'node_info',
      landingPageUrl: 'landing_page_url',
      clickId: 'click_id',
      productId: 'product_id',
      ip: 'ip',
      ua: 'ua',
      liveRoomId: 'live_room_id',
      liveStartTime: 'live_start_time',
      extInfo: 'ext_info',
      liveSessionId: 'live_session_id',
      marketingChannel: 'marketing_channel',
      rtaTraceId: 'rta_trace_id',
      rtaExpId: 'rta_exp_id',
      rtbTraceId: 'rtb_trace_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      marketingMode: 'string',
      encryptionType: 'string',
      encryptedUserId: 'string',
      eventTime: 'string',
      nodeType: 'string',
      nodeInfo: 'string',
      landingPageUrl: 'string',
      clickId: 'string',
      productId: 'string',
      ip: 'string',
      ua: 'string',
      liveRoomId: 'string',
      liveStartTime: 'string',
      extInfo: 'string',
      liveSessionId: 'string',
      marketingChannel: 'string',
      rtaTraceId: 'string',
      rtaExpId: 'string',
      rtbTraceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktLiveeffectResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyMktRealtimemktRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 加密类型，MD5，32位[小]
  encryptionType: string;
  // 实时营销人群列表
  realtimeMktAudienceList: RealtimeMktAudience[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      encryptionType: 'encryption_type',
      realtimeMktAudienceList: 'realtime_mkt_audience_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      encryptionType: 'string',
      realtimeMktAudienceList: { 'type': 'array', 'itemType': RealtimeMktAudience },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyMktRealtimemktResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktMonitordataRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 回传请求对应id
  requestId: string;
  // 监测数据回传数据类型，仅支持: POLICY_DATA（保单信息）, CANCELLATION_DATA（退保信息）, RENEWAL_DATA（续费信息）
  dataType: string;
  // 监测数据回传内容
  dataContent: string;
  // 与待传营销数据相关联的项目id 结合数科网关租户id进行鉴权
  projectId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      dataType: 'data_type',
      dataContent: 'data_content',
      projectId: 'project_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      dataType: 'string',
      dataContent: 'string',
      projectId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktMonitordataResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 回传请求对应id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyEmbedoemautoinsuranceEventRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求唯一标识
  requestNo: string;
  // 事件类型
  eventType: string;
  // 事件发生时间，格式：yyyy-MM-dd HH:mm:ss
  eventTime: string;
  // 事件业务数据，JSON格式字符串
  data: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      eventType: 'event_type',
      eventTime: 'event_time',
      data: 'data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      eventType: 'string',
      eventTime: 'string',
      data: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyEmbedoemautoinsuranceEventResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 0=成功，非0=失败
  code?: number;
  // 返回消息
  message?: string;
  // 是否成功
  success?: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      code: 'code',
      message: 'message',
      success: 'success',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      code: 'number',
      message: 'string',
      success: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktMediastatisticaldataRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id
  requestId: string;
  // 项目id
  projectId: string;
  // 数据渠道来源，广点通(gdt) / 巨量引擎(oceanengine) / 快手(kuaishou) / 百度(baidu)
  mediaSource: string;
  // 统计维度，区分账号（ACCOUNT） 、广告计划(ADVERTISEMENT) 、 素材（MATERIAL）
  dimension: string;
  // 统计数据
  statisticalDataList: StatisticalDataDTO[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      mediaSource: 'media_source',
      dimension: 'dimension',
      statisticalDataList: 'statistical_data_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      mediaSource: 'string',
      dimension: 'string',
      statisticalDataList: { 'type': 'array', 'itemType': StatisticalDataDTO },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktMediastatisticaldataResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktEffectsimpleRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一；若重复，则更新原数据
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 营销模式，枚举：LIVE_STREAMING-直播投流、ADVERTISING-广告投流、AI_WECHAT-AI企微、BPO_SHORT_HANG-BPO挂短、BPO_OFFICIAL_ACCOUNT-BPO公众号、SMS-短信
  marketingMode?: string;
  // 投保特征短链，挂短模式必填
  insureShortUrl?: string;
  // 加密类型：MD5，32位[小]
  encryptionType: string;
  // 加密用户标识
  encryptedUserId: string;
  // 用以识别当前用户点击投保页面的唯一标识
  landingVisitId: string;
  // 事件类型（节点类：LIVE_STREAMING_START/LIVE_STREAMING_END/FORM_SUBMIT/POLICY_ISSUE/PREMIUM_PAYMENT/UNDERWRITING；标签类：LABEL_SMS_SEND/LABEL_ADD/LABEL_RENEWAL_M2/LABEL_RENEWAL_M3/LABEL_INTENTION）
  nodeType: string;
  // 事件状态，节点类：0-未完成 1-已完成；标签类：支持1-X格式（X为标签值）
  nodeStatus: string;
  // 事件完成时间（yyyy-MM-dd HH:mm:ss）
  eventTime: string;
  // 扩展json字段，最大2048字符，用于传递isfrommy数据源、年化保费等扩展信息
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      marketingMode: 'marketing_mode',
      insureShortUrl: 'insure_short_url',
      encryptionType: 'encryption_type',
      encryptedUserId: 'encrypted_user_id',
      landingVisitId: 'landing_visit_id',
      nodeType: 'node_type',
      nodeStatus: 'node_status',
      eventTime: 'event_time',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      marketingMode: 'string',
      insureShortUrl: 'string',
      encryptionType: 'string',
      encryptedUserId: 'string',
      landingVisitId: 'string',
      nodeType: 'string',
      nodeStatus: 'string',
      eventTime: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktEffectsimpleResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyMktserviceproviderAudiencecircleRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一；
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 业务场景标识
  bizScene: string;
  // 加密类型，MD5 32位小写
  encryptionType: string;
  // 加密用户标识
  encryptedUserIds: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      bizScene: 'biz_scene',
      encryptionType: 'encryption_type',
      encryptedUserIds: 'encrypted_user_ids',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      bizScene: 'string',
      encryptionType: 'string',
      encryptedUserIds: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyMktserviceproviderAudiencecircleResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id，每一次请求保持唯一；
  requestId?: string;
  // 批次号
  batchNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
      batchNo: 'batch_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
      batchNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasBankcardLivenessRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品码：BANKCARD_LIVENESS
  productCode: string;
  // 请求ID，最大32位字母数字，客户生成保证唯一
  requestId: string;
  // 银行卡号（AES加密）
  bankCardNo: string;
  // 银行卡类型：1-借记卡+贷记卡（默认），2-借记卡，3-贷记卡
  bankCardType?: string;
  // 加密类型
  encryptionType?: string;
  // 加密用户ID（身份证号或手机号的AES加密）
  encryptedUserId: string;
  // 查询日期，格式yyyyMMdd
  queryDate?: string;
  // 扩展信息（JSON字符串）
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      bankCardNo: 'bank_card_no',
      bankCardType: 'bank_card_type',
      encryptionType: 'encryption_type',
      encryptedUserId: 'encrypted_user_id',
      queryDate: 'query_date',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      bankCardNo: 'string',
      bankCardType: 'string',
      encryptionType: 'string',
      encryptedUserId: 'string',
      queryDate: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasBankcardLivenessResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 业务结果（JSON字符串）
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackAasBankcardLivenessRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品码：BANKCARD_LIVENESS
  productCode: string;
  // 请求ID，最大32位字母数字
  requestId: string;
  // 银行卡号（AES加密）
  bankCardNo: string;
  // 加密用户ID（身份证号或手机号的AES加密）
  encryptedUserId: string;
  // 活跃度结果
  livenessResult: string;
  // 活跃度评分（0-100）
  livenessScore?: string;
  // 原查询日期，格式yyyyMMdd
  queryDate?: string;
  // 回调时间，格式yyyyMMddHHmmss
  callbackTime?: string;
  // 扩展信息（JSON字符串）
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      bankCardNo: 'bank_card_no',
      encryptedUserId: 'encrypted_user_id',
      livenessResult: 'liveness_result',
      livenessScore: 'liveness_score',
      queryDate: 'query_date',
      callbackTime: 'callback_time',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      bankCardNo: 'string',
      encryptedUserId: 'string',
      livenessResult: 'string',
      livenessScore: 'string',
      queryDate: 'string',
      callbackTime: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackAasBankcardLivenessResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 业务结果（JSON字符串）
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasDataBankcardlivenessRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品码：BANKCARD_LIVENESS
  productCode: string;
  // 请求ID，最大32位字母数字，客户生成保证唯一
  requestId: string;
  // 身份证号（AES加密），与mobile_no二选一
  idNumber?: string;
  // 身份类型：ID_CARD（默认）/PASSPORT
  idType?: string;
  // 手机号（AES加密），与id_number二选一
  mobileNo?: string;
  // 姓名（AES加密）
  certName?: string;
  // 银行编码列表（JSONArray字符串）
  bankCode: string;
  // 查询卡种：1-借记卡+贷记卡（默认），2-借记卡，3-贷记卡
  bankCardType?: string;
  // 扩展字段-版本号
  externParam?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      idNumber: 'id_number',
      idType: 'id_type',
      mobileNo: 'mobile_no',
      certName: 'cert_name',
      bankCode: 'bank_code',
      bankCardType: 'bank_card_type',
      externParam: 'extern_param',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      idNumber: 'string',
      idType: 'string',
      mobileNo: 'string',
      certName: 'string',
      bankCode: 'string',
      bankCardType: 'string',
      externParam: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryAasDataBankcardlivenessResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 响应ID（安科req_msg_id），回传接口必传
  historyRequestId?: string;
  // 银行活跃度详情（JSONArray，排最前最活跃）
  livenessInfo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      historyRequestId: 'history_request_id',
      livenessInfo: 'liveness_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      historyRequestId: 'string',
      livenessInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackAasDataBankcardlivenessRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品码：BANKCARD_LIVENESS
  productCode: string;
  // 请求ID，最大32位字母数字
  requestId: string;
  // 响应ID（原查询接口返回的history_request_id）
  historyRequestId: string;
  // 绑卡页面银行排序（从上到下）
  bankDisplay?: string;
  // 用户选卡银行
  interimSelectedBankCode?: string;
  // 用户绑卡银行
  bindBankCode: string;
  // 用户最终绑卡银行在页面上的排序
  bindBankDisplay?: string;
  // 卡类型：DC-储蓄卡，CC-信用卡
  bankType: string;
  // 第一期是否扣款成功
  firstDeduction: boolean;
  // 第一期扣款金额
  firstDeductionAmount?: string;
  // 第二期是否扣款成功
  secondDeduction?: boolean;
  // 第二期扣款金额
  secondDeductionAmount?: string;
  // 第三期是否扣款成功
  thirdDeduction?: boolean;
  // 第三期扣款金额
  thirdDeductionAmount?: string;
  // 第四期是否扣款成功
  fourthDeduction?: boolean;
  // 第四期扣款金额
  fourthDeductionAmount?: string;
  // 第五期是否扣款成功
  fifthDeduction?: boolean;
  // 第五期扣款成功金额
  fifthDeductionAmount?: string;
  // 第六期是否扣款成功
  sixthDeduction?: boolean;
  // 第六期扣款金额
  sixthDeductionAmount?: string;
  // 第七期是否扣款成功
  seventhDeduction?: boolean;
  // 第七期扣款金额
  seventhDeductionAmount?: string;
  // 第八期是否扣款成功
  eighthDeduction?: boolean;
  // 第八期扣款金额
  eighthDeductionAmount?: string;
  // 第九期是否扣款成功
  ninthDeduction?: boolean;
  // 第九期扣款金额
  ninthDeductionAmount?: string;
  // 第十期是否扣款成功
  tenthDeduction?: boolean;
  // 第十期扣款金额
  tenthDeductionAmount?: string;
  // 第十一期是否扣款成功
  eleventhDeduction?: boolean;
  // 第十一期扣款金额
  eleventhDeductionAmount?: string;
  // 第十二期是否扣款成功
  twelfthDeduction?: boolean;
  // 第十二期扣款金额
  twelfthDeductionAmount?: string;
  // 第十三期是否扣款成功
  thirteenthDeduction?: boolean;
  // 第十三期扣款金额
  thirteenthDeductionAmount?: string;
  // 扩展信息
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      historyRequestId: 'history_request_id',
      bankDisplay: 'bank_display',
      interimSelectedBankCode: 'interim_selected_bank_code',
      bindBankCode: 'bind_bank_code',
      bindBankDisplay: 'bind_bank_display',
      bankType: 'bank_type',
      firstDeduction: 'first_deduction',
      firstDeductionAmount: 'first_deduction_amount',
      secondDeduction: 'second_deduction',
      secondDeductionAmount: 'second_deduction_amount',
      thirdDeduction: 'third_deduction',
      thirdDeductionAmount: 'third_deduction_amount',
      fourthDeduction: 'fourth_deduction',
      fourthDeductionAmount: 'fourth_deduction_amount',
      fifthDeduction: 'fifth_deduction',
      fifthDeductionAmount: 'fifth_deduction_amount',
      sixthDeduction: 'sixth_deduction',
      sixthDeductionAmount: 'sixth_deduction_amount',
      seventhDeduction: 'seventh_deduction',
      seventhDeductionAmount: 'seventh_deduction_amount',
      eighthDeduction: 'eighth_deduction',
      eighthDeductionAmount: 'eighth_deduction_amount',
      ninthDeduction: 'ninth_deduction',
      ninthDeductionAmount: 'ninth_deduction_amount',
      tenthDeduction: 'tenth_deduction',
      tenthDeductionAmount: 'tenth_deduction_amount',
      eleventhDeduction: 'eleventh_deduction',
      eleventhDeductionAmount: 'eleventh_deduction_amount',
      twelfthDeduction: 'twelfth_deduction',
      twelfthDeductionAmount: 'twelfth_deduction_amount',
      thirteenthDeduction: 'thirteenth_deduction',
      thirteenthDeductionAmount: 'thirteenth_deduction_amount',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      historyRequestId: 'string',
      bankDisplay: 'string',
      interimSelectedBankCode: 'string',
      bindBankCode: 'string',
      bindBankDisplay: 'string',
      bankType: 'string',
      firstDeduction: 'boolean',
      firstDeductionAmount: 'string',
      secondDeduction: 'boolean',
      secondDeductionAmount: 'string',
      thirdDeduction: 'boolean',
      thirdDeductionAmount: 'string',
      fourthDeduction: 'boolean',
      fourthDeductionAmount: 'string',
      fifthDeduction: 'boolean',
      fifthDeductionAmount: 'string',
      sixthDeduction: 'boolean',
      sixthDeductionAmount: 'string',
      seventhDeduction: 'boolean',
      seventhDeductionAmount: 'string',
      eighthDeduction: 'boolean',
      eighthDeductionAmount: 'string',
      ninthDeduction: 'boolean',
      ninthDeductionAmount: 'string',
      tenthDeduction: 'boolean',
      tenthDeductionAmount: 'string',
      eleventhDeduction: 'boolean',
      eleventhDeductionAmount: 'string',
      twelfthDeduction: 'boolean',
      twelfthDeductionAmount: 'string',
      thirteenthDeduction: 'boolean',
      thirteenthDeductionAmount: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackAasDataBankcardlivenessResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class V2AasDataBankcardlivenessCallbackRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品码：BANKCARD_LIVENESS
  productCode: string;
  // 请求ID，最大32位字母数字
  requestId: string;
  // 响应ID（原查询接口返回的history_request_id）
  historyRequestId: string;
  // 绑卡页面银行排序（从上到下）
  bankDisplay?: string;
  // 用户选卡银行
  interimSelectedBankCode?: string;
  // 用户绑卡银行
  bindBankCode: string;
  // 用户最终绑卡银行在页面上的排序
  bindBankDisplay?: string;
  // 卡类型：DC-储蓄卡，CC-信用卡
  bankType: string;
  // 第一期是否扣款成功
  firstDeduction?: boolean;
  // 第一期扣款金额
  firstDeductionAmount?: string;
  // 第二期是否扣款成功
  secondDeduction?: boolean;
  // 第二期扣款金额
  secondDeductionAmount?: string;
  // 第三期是否扣款成功
  thirdDeduction?: boolean;
  // 第三期扣款金额
  thirdDeductionAmount?: string;
  // 第四期是否扣款成功
  fourthDeduction?: boolean;
  // 第四期扣款金额
  fourthDeductionAmount?: string;
  // 第五期是否扣款成功
  fifthDeduction?: boolean;
  // 第五期扣款金额
  fifthDeductionAmount?: string;
  // 第六期是否扣款成功
  sixthDeduction?: boolean;
  // 第六期扣款金额
  sixthDeductionAmount?: string;
  // 第七期是否扣款成功
  seventhDeduction?: boolean;
  // 第七期扣款金额
  seventhDeductionAmount?: string;
  // 第八期是否扣款成功
  eighthDeduction?: boolean;
  // 第八期扣款金额
  eighthDeductionAmount?: string;
  // 第九期是否扣款成功
  ninthDeduction?: boolean;
  // 第九期扣款金额
  ninthDeductionAmount?: string;
  // 第十期是否扣款成功
  tenthDeduction?: boolean;
  // 第十期扣款金额
  tenthDeductionAmount?: string;
  // 第十一期是否扣款成功
  eleventhDeduction?: boolean;
  // 第十一期扣款金额
  eleventhDeductionAmount?: string;
  // 第十二期是否扣款成功
  twelfthDeduction?: boolean;
  // 第十二期扣款金额
  twelfthDeductionAmount?: string;
  // 第十三期是否扣款成功
  thirteenthDeduction?: boolean;
  // 第十三期扣款金额
  thirteenthDeductionAmount?: string;
  // 扩展信息
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      requestId: 'request_id',
      historyRequestId: 'history_request_id',
      bankDisplay: 'bank_display',
      interimSelectedBankCode: 'interim_selected_bank_code',
      bindBankCode: 'bind_bank_code',
      bindBankDisplay: 'bind_bank_display',
      bankType: 'bank_type',
      firstDeduction: 'first_deduction',
      firstDeductionAmount: 'first_deduction_amount',
      secondDeduction: 'second_deduction',
      secondDeductionAmount: 'second_deduction_amount',
      thirdDeduction: 'third_deduction',
      thirdDeductionAmount: 'third_deduction_amount',
      fourthDeduction: 'fourth_deduction',
      fourthDeductionAmount: 'fourth_deduction_amount',
      fifthDeduction: 'fifth_deduction',
      fifthDeductionAmount: 'fifth_deduction_amount',
      sixthDeduction: 'sixth_deduction',
      sixthDeductionAmount: 'sixth_deduction_amount',
      seventhDeduction: 'seventh_deduction',
      seventhDeductionAmount: 'seventh_deduction_amount',
      eighthDeduction: 'eighth_deduction',
      eighthDeductionAmount: 'eighth_deduction_amount',
      ninthDeduction: 'ninth_deduction',
      ninthDeductionAmount: 'ninth_deduction_amount',
      tenthDeduction: 'tenth_deduction',
      tenthDeductionAmount: 'tenth_deduction_amount',
      eleventhDeduction: 'eleventh_deduction',
      eleventhDeductionAmount: 'eleventh_deduction_amount',
      twelfthDeduction: 'twelfth_deduction',
      twelfthDeductionAmount: 'twelfth_deduction_amount',
      thirteenthDeduction: 'thirteenth_deduction',
      thirteenthDeductionAmount: 'thirteenth_deduction_amount',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      requestId: 'string',
      historyRequestId: 'string',
      bankDisplay: 'string',
      interimSelectedBankCode: 'string',
      bindBankCode: 'string',
      bindBankDisplay: 'string',
      bankType: 'string',
      firstDeduction: 'boolean',
      firstDeductionAmount: 'string',
      secondDeduction: 'boolean',
      secondDeductionAmount: 'string',
      thirdDeduction: 'boolean',
      thirdDeductionAmount: 'string',
      fourthDeduction: 'boolean',
      fourthDeductionAmount: 'string',
      fifthDeduction: 'boolean',
      fifthDeductionAmount: 'string',
      sixthDeduction: 'boolean',
      sixthDeductionAmount: 'string',
      seventhDeduction: 'boolean',
      seventhDeductionAmount: 'string',
      eighthDeduction: 'boolean',
      eighthDeductionAmount: 'string',
      ninthDeduction: 'boolean',
      ninthDeductionAmount: 'string',
      tenthDeduction: 'boolean',
      tenthDeductionAmount: 'string',
      eleventhDeduction: 'boolean',
      eleventhDeductionAmount: 'string',
      twelfthDeduction: 'boolean',
      twelfthDeductionAmount: 'string',
      thirteenthDeduction: 'boolean',
      thirteenthDeductionAmount: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class V2AasDataBankcardlivenessCallbackResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetMktExtresulturlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一，若重复，则报错
  requestId: string;
  // 项目ID，蚂蚁分配
  projectId: string;
  // 上传营销标识，来源于上传结果通知中的uploadMktNo
  uploadMktNo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      uploadMktNo: 'upload_mkt_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      uploadMktNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetMktExtresulturlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId: string;
  // 析出文件下载链接（OSS签名URL，当前有效期24小时）；为空表示析出结果尚未生成，请稍后重试。从底包上传开始7日内链接失效仍可继续获取
  fileUrl?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
      fileUrl: 'file_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
      fileUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveLeadOpportunitiesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // string
  /**
   * @remarks
   * 待上传文件
   */
  fileObject?: Readable;
  /**
   * @remarks
   * 待上传文件名
   */
  fileObjectName?: string;
  fileId: string;
  // 请求id，每一次请求保持唯一，若重复，则报错；
  requestId: string;
  // 产品编码，蚂蚁分配
  productCode: string;
  // 业务入参json格式字符串action_type:场景类型:FULL_PUSH-首次下发，携带底包文件,TRIGGER_PUSH-圈客周期变更触发，不携带文件；不传按 FULL_PUSH 处理;accept_no:首次 FULL_PUSH 受理回执返回的受理号，蚂蚁校验存在对应首次下发记录（查无记录受理失败）；FULL_PUSH 由蚂蚁生成并随受理回执返回;update_cycle{"cycleType":"WEEKLY","cycleValue":3,"time":"10:00"}	圈客周期,每周示例：{"cycleType":"WEEKLY","cycleValue":3,"time":"10:00"}，每月示例：每月10号 {"cycleType":"MONTHLY","cycleValue":10,"time":"10:00"}
  bizContent: string;
  // 固定值：PAST_MED（既往症人群评分）业务场景
  bizType: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      requestId: 'request_id',
      productCode: 'product_code',
      bizContent: 'biz_content',
      bizType: 'biz_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      requestId: 'string',
      productCode: 'string',
      bizContent: 'string',
      bizType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveLeadOpportunitiesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  // 受理号：FULL_PUSH 为蚂蚁生成的受理号；TRIGGER_PUSH 为原批次受理号
  acceptNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
      acceptNo: 'accept_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
      acceptNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PostbackLeadReceiveRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // string
  /**
   * @remarks
   * 待上传文件
   */
  fileObject?: Readable;
  /**
   * @remarks
   * 待上传文件名
   */
  fileObjectName?: string;
  fileId: string;
  // 请求id，每一次请求保持唯一，若重复，则报错；
  requestId: string;
  // 业务参数json，updateCycle等字段
  bizContent: string;
  // 本次固定传LMKT_LEADS_TRANSFER
  productCode: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      requestId: 'request_id',
      bizContent: 'biz_content',
      productCode: 'product_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      requestId: 'string',
      bizContent: 'string',
      productCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PostbackLeadReceiveResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 返回结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktLifeeffectRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一；若重复，则更新原数据
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 加密类型：MD5，32位[小]
  encryptionType?: string;
  // 加密用户标识，lead_id为空时必填
  encryptedUserId?: string;
  // 事件类型（节点类：LIVE_STREAMING_START/LIVE_STREAMING_END/FORM_SUBMIT/POLICY_ISSUE/PREMIUM_PAYMENT/UNDERWRITING/WECHAT_ADDED/FIRST_TOUCH/PLAN_DELIVERED；标签类：LABEL_SMS_SEND/LABEL_ADD/LABEL_RENEWAL_M2/LABEL_RENEWAL_M3/LABEL_INTENTION）
  nodeType: string;
  // 事件状态，节点类：0-未完成 1-已完成；标签类：支持1-X格式（X为标签值）
  nodeStatus: string;
  // 事件完成时间（yyyy-MM-dd HH:mm:ss）
  eventTime: string;
  // 扩展json字段，最大2048字符，用于传递isfrommy数据源、年化保费等扩展信息
  extInfo?: string;
  // 统一线索ID
  leadId: string;
  // 加V链路，可选类型：LANDING_PAGE_ADD、WECHAT_LINK_ADD、SMS_VERIFY_CODE_ADD、SEAT_DIRECT_ADD
  leadType?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      encryptionType: 'encryption_type',
      encryptedUserId: 'encrypted_user_id',
      nodeType: 'node_type',
      nodeStatus: 'node_status',
      eventTime: 'event_time',
      extInfo: 'ext_info',
      leadId: 'lead_id',
      leadType: 'lead_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      encryptionType: 'string',
      encryptedUserId: 'string',
      nodeType: 'string',
      nodeStatus: 'string',
      eventTime: 'string',
      extInfo: 'string',
      leadId: 'string',
      leadType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktLifeeffectResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyMktLifeleadRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id
  requestId: string;
  // 保险营销项目ID，由蚂蚁提供
  projectId: string;
  // 加密类型：MD5 / SHA256 / MOBILE，整批一致
  encryptionType: string;
  // 线索明细
  leadList: LifeLeadItem[];
  // 批次级扩展字段
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      encryptionType: 'encryption_type',
      leadList: 'lead_list',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      encryptionType: 'string',
      leadList: { 'type': 'array', 'itemType': LifeLeadItem },
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyMktLifeleadResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 回传请求号
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiptMktLifeleadRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 回执请求ID
  requestId: string;
  // 保险营销项目ID
  projectId: string;
  // 线索接收请求时的请求id，用于命中线索批次
  registerRequestId: string;
  // 统一线索ID，须与该批次通知时一致
  leadId: string;
  // 外呼任务ID，蚂蚁据此映射加V链路
  taskId: string;
  // 服务商外呼流水号
  outSerialNo?: string;
  // 外呼回执明细的 JSON 字符串
  messageDetail: string;
  // 扩展字段（JSON 字符串）
  extInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      registerRequestId: 'register_request_id',
      leadId: 'lead_id',
      taskId: 'task_id',
      outSerialNo: 'out_serial_no',
      messageDetail: 'message_detail',
      extInfo: 'ext_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      registerRequestId: 'string',
      leadId: 'string',
      taskId: 'string',
      outSerialNo: 'string',
      messageDetail: 'string',
      extInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiptMktLifeleadResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 回传请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class RegisterMktLifeleadRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id
  requestId: string;
  // 保险营销项目ID，由蚂蚁提供
  projectId: string;
  // 加密类型：MD5 / SHA256 / MOBILE，整批一致
  encryptionType: string;
  // 线索明细
  leadList: LifeLeadItem[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      encryptionType: 'encryption_type',
      leadList: 'lead_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      encryptionType: 'string',
      leadList: { 'type': 'array', 'itemType': LifeLeadItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class RegisterMktLifeleadResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 回传请求号
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInquiryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 询价id
  inquiryNoInner: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      inquiryNoInner: 'inquiry_no_inner',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      inquiryNoInner: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInquiryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 报价内容
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SubmitInquiryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // inquiryNo
  inquiryNo: string;
  // 询价平台
  inquirePlatform: string;
  // 单次保额
  singleInsuranceAmount: string;
  // 总保额
  totalInsuranceAmount: string;
  // 询价基础材料列表
  materialList?: string;
  // 询价标的列表
  objectList?: string;
  // 保司编号
  insuranceCompanyNo: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司项目代码
  insuranceProjectCode: string;
  // 保司方案代码
  insuranceOptionsCode: string;
  // 询价人(名称、证件号、证件类型)
  inquirer: string;
  // 投保人(可空)
  applicant?: string;
  // 被保人列表(可空)
  insuredList?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      inquiryNo: 'inquiry_no',
      inquirePlatform: 'inquire_platform',
      singleInsuranceAmount: 'single_insurance_amount',
      totalInsuranceAmount: 'total_insurance_amount',
      materialList: 'material_list',
      objectList: 'object_list',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      inquirer: 'inquirer',
      applicant: 'applicant',
      insuredList: 'insured_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      inquiryNo: 'string',
      inquirePlatform: 'string',
      singleInsuranceAmount: 'string',
      totalInsuranceAmount: 'string',
      materialList: 'string',
      objectList: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      inquirer: 'string',
      applicant: 'string',
      insuredList: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SubmitInquiryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 报价内容
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryDataDisasterRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 行政区域代码
  areaCode: string;
  // 灾害类型：df:⼤⻛，by:暴⾬，xz:雪灾
  disasterType: string;
  // 查询起始日期
  startDate: string;
  // 查询截止日期
  endDate: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      areaCode: 'area_code',
      disasterType: 'disaster_type',
      startDate: 'start_date',
      endDate: 'end_date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      areaCode: 'string',
      disasterType: 'string',
      startDate: 'string',
      endDate: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryDataDisasterResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 历史灾害内容
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryDataWeatherRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 行政区域代码
  areaCode?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      areaCode: 'area_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      areaCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryDataWeatherResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 实时气象内容
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SyncQuoteRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 询价申请号
  inquiryNo?: string;
  // 询价平台
  inquirePlatform?: string;
  // 单次保额
  singleInsuranceAmount: string;
  // 总保额
  totalInsuranceAmount: string;
  // 询价基础材料
  materialList?: string;
  // 标的材料列表
  objectList?: string;
  // 保司编号
  insuranceCompanyNo: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司项目代码
  insuranceProjectCode: string;
  // 保司方案代码
  insuranceOptionsCode: string;
  // 询价人
  inquirer?: string;
  // 投保人
  applicant?: string;
  // 被保人列表
  insuredList?: string;
  // 报价结果
  quotation?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      inquiryNo: 'inquiry_no',
      inquirePlatform: 'inquire_platform',
      singleInsuranceAmount: 'single_insurance_amount',
      totalInsuranceAmount: 'total_insurance_amount',
      materialList: 'material_list',
      objectList: 'object_list',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      inquirer: 'inquirer',
      applicant: 'applicant',
      insuredList: 'insured_list',
      quotation: 'quotation',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      inquiryNo: 'string',
      inquirePlatform: 'string',
      singleInsuranceAmount: 'string',
      totalInsuranceAmount: 'string',
      materialList: 'string',
      objectList: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      inquirer: 'string',
      applicant: 'string',
      insuredList: 'string',
      quotation: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SyncQuoteResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 业务返回值
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyUnderwritingRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报价单编号（蚂蚁内部）
  quotationNoInner?: string;
  // 承保申请号（保司）
  insuranceApplicationNo: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司项目代码
  insuranceProjectCode: string;
  // 保司方案代码
  insuranceOptionsCode: string;
  // 投保人信息(名称、证件号、证件类型)
  applicant: string;
  // 被保人列表(可空)
  insuredList?: string;
  // 受益人列表(可空)
  beneficiaryList?: string;
  // 投保标的列表
  objectList?: string;
  // 保险起期 yyyy-MM-dd HH:mm:ss
  insurancePeriodStart: string;
  // 保险止期 yyyy-MM-dd HH:mm:ss
  insurancePeriodEnd?: string;
  // 保期（天）
  insurancePeriod: number;
  // 申请保额， {
  // 		"cent": 20000,
  // 		"currency": "CNY"
  // 	}
  appliedInsuranceAmount: string;
  // 保费
  appliedPremium: string;
  // 保费费率
  premiumRate: string;
  // 承保申请的报价相关内容
  quotation?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      quotationNoInner: 'quotation_no_inner',
      insuranceApplicationNo: 'insurance_application_no',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      applicant: 'applicant',
      insuredList: 'insured_list',
      beneficiaryList: 'beneficiary_list',
      objectList: 'object_list',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      insurancePeriod: 'insurance_period',
      appliedInsuranceAmount: 'applied_insurance_amount',
      appliedPremium: 'applied_premium',
      premiumRate: 'premium_rate',
      quotation: 'quotation',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      quotationNoInner: 'string',
      insuranceApplicationNo: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      applicant: 'string',
      insuredList: 'string',
      beneficiaryList: 'string',
      objectList: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      insurancePeriod: 'number',
      appliedInsuranceAmount: 'string',
      appliedPremium: 'string',
      premiumRate: 'string',
      quotation: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyUnderwritingResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 承保申请结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryUnderwritingRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 承保申请号（蚂蚁内部）
  insuranceApplicationNoInner: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNoInner: 'insurance_application_no_inner',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNoInner: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryUnderwritingResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 承保申请结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryPolicyFileRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 蚂蚁侧保单唯一ID
  insurancePolicyNoInner: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insurancePolicyNoInner: 'insurance_policy_no_inner',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insurancePolicyNoInner: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryPolicyFileResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 查询的保单信息
  ossUrl?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      ossUrl: 'oss_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      ossUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyInsureRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 投保申请号-外部，业务侧需保证唯一
  insuranceApplicationNo: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司项目代码
  insuranceProjectCode: string;
  // 保司方案代码
  insuranceOptionsCode: string;
  // 投保人信息(名称-memberName、证件号-certNo、证件类型-certType、手机号-memberMobileNo)
  applicant: string;
  // 被保人列表(可空)，json格式参见投保人信息
  insuredList?: string;
  // 受益人列表(可空)
  beneficiaryList?: string;
  // 保险起期
  insurancePeriodStart: string;
  // 保险止期
  insurancePeriodEnd?: string;
  // 申请保额，支持多币种， { "cent": 10000, "currency": "CNY" }
  appliedInsuranceAmount: string;
  // 保期，单位：天
  insurancePeriod?: number;
  // 投保标的List，动态字段，根据险种所配置的标的传值
  insuredObjectList?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNo: 'insurance_application_no',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      applicant: 'applicant',
      insuredList: 'insured_list',
      beneficiaryList: 'beneficiary_list',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      appliedInsuranceAmount: 'applied_insurance_amount',
      insurancePeriod: 'insurance_period',
      insuredObjectList: 'insured_object_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNo: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      applicant: 'string',
      insuredList: 'string',
      beneficiaryList: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      appliedInsuranceAmount: 'string',
      insurancePeriod: 'number',
      insuredObjectList: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyInsureResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 投保申请结果，不同险种可能返回不同，具体参见相关文档
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyPolicyResultRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 蚂蚁承保申请号
  insuranceApplicationNoInner: string;
  // 保单号
  policyNo: string;
  // 保额，JSON格式
  insuranceAmount: string;
  // 保费,json格式
  insurancePremium: string;
  // 保险起期 yyyy-MM-dd HH:mm:ss
  insurancePeriodStart: string;
  // 保险止期 yyyy-MM-dd HH:mm:ss
  insurancePeriodEnd: string;
  // 电子保单URL
  policyUrl?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNoInner: 'insurance_application_no_inner',
      policyNo: 'policy_no',
      insuranceAmount: 'insurance_amount',
      insurancePremium: 'insurance_premium',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      policyUrl: 'policy_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNoInner: 'string',
      policyNo: 'string',
      insuranceAmount: 'string',
      insurancePremium: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      policyUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyPolicyResultResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 保单同步结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyClaimRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案单号
  claimNotificationFormNo: string;
  // 保单号
  insurancePolicyNo: string;
  // 保司编号
  insuranceCompanyNo: string;
  // 保险产品代码
  trustworthyValueInsuranceTypeCode?: string;
  // 保司项目代码
  insuranceOptionsCode?: string;
  //  保司项目代码
  insuranceProjectCode?: string;
  // 出险时间
  lossOccurredTime: string;
  // 出险原因
  lossOccurredReason: string;
  // 出险地点
  lossOccurredAddress: string;
  // 出险标的列表
  objectList?: string;
  // 报案金额
  claimNotificationAmountLocalCurrency: string;
  // 报案人
  reporter: string;
  // 报案材料列表
  materialList?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      claimNotificationFormNo: 'claim_notification_form_no',
      insurancePolicyNo: 'insurance_policy_no',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceOptionsCode: 'insurance_options_code',
      insuranceProjectCode: 'insurance_project_code',
      lossOccurredTime: 'loss_occurred_time',
      lossOccurredReason: 'loss_occurred_reason',
      lossOccurredAddress: 'loss_occurred_address',
      objectList: 'object_list',
      claimNotificationAmountLocalCurrency: 'claim_notification_amount_local_currency',
      reporter: 'reporter',
      materialList: 'material_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      claimNotificationFormNo: 'string',
      insurancePolicyNo: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceOptionsCode: 'string',
      insuranceProjectCode: 'string',
      lossOccurredTime: 'string',
      lossOccurredReason: 'string',
      lossOccurredAddress: 'string',
      objectList: 'string',
      claimNotificationAmountLocalCurrency: 'string',
      reporter: 'string',
      materialList: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyClaimResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 报案响应
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CancelClaimRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案单编号（蚂蚁内部）
  claimNotificationFormNoInner: string;
  // 报案撤销附加内容
  bizInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      claimNotificationFormNoInner: 'claim_notification_form_no_inner',
      bizInfo: 'biz_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      claimNotificationFormNoInner: 'string',
      bizInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CancelClaimResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // biz_result
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateClaimMaterialRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案单号（蚂蚁内部）
  claimNotificationFormNoInner: string;
  // 报案号（保司）
  claimNotificationNo: string;
  // 报案材料列表
  materialList: string;
  // 不传值，默认（1-已完毕）
  // 0：未完毕
  // 1：已完毕
  isFinished?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      claimNotificationFormNoInner: 'claim_notification_form_no_inner',
      claimNotificationNo: 'claim_notification_no',
      materialList: 'material_list',
      isFinished: 'is_finished',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      claimNotificationFormNoInner: 'string',
      claimNotificationNo: 'string',
      materialList: 'string',
      isFinished: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateClaimMaterialResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // biz_result
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmClaimSettleRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案单编号（蚂蚁内部）
  claimNotificationFormNoInner: string;
  // 附加内容
  bizInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      claimNotificationFormNoInner: 'claim_notification_form_no_inner',
      bizInfo: 'biz_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      claimNotificationFormNoInner: 'string',
      bizInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmClaimSettleResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // biz_result
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FinishClaimSettleRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案单编号（蚂蚁内部）
  claimNotificationFormNoInner: string;
  // 报案号（保司）
  claimNotificationNo?: string;
  // 赔付受理结果：01--受理、02--拒赔
  acceptResult: string;
  // 受理结论
  acceptNote?: string;
  // 支付信息
  tradeInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      claimNotificationFormNoInner: 'claim_notification_form_no_inner',
      claimNotificationNo: 'claim_notification_no',
      acceptResult: 'accept_result',
      acceptNote: 'accept_note',
      tradeInfo: 'trade_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      claimNotificationFormNoInner: 'string',
      claimNotificationNo: 'string',
      acceptResult: 'string',
      acceptNote: 'string',
      tradeInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FinishClaimSettleResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // biz_result
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyEndorsementStrategyRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 承保申请编号（蚂蚁内部）
  insuranceApplicationNoInner: string;
  // 投保人信息(名称、证件号、证件类型)
  applicant?: string;
  // 被保人列表
  insuredList?: string;
  // 受益人列表
  beneficiaryList?: string;
  // 投保标的列表
  objectList?: string;
  // 保险起期 yyyy-MM-dd HH:mm:ss
  insurancePeriodStart?: string;
  // 保险止期 yyyy-MM-dd HH:mm:ss
  insurancePeriodEnd?: string;
  // 保期（天）
  insurancePeriod?: number;
  // 申请保额， { "cent": 20000, "currency": "CNY" }
  appliedInsuranceAmount?: string;
  // 保费， { "cent": 20000, "currency": "CNY" }
  appliedPremium?: string;
  // 保费费率
  premiumRate?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNoInner: 'insurance_application_no_inner',
      applicant: 'applicant',
      insuredList: 'insured_list',
      beneficiaryList: 'beneficiary_list',
      objectList: 'object_list',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      insurancePeriod: 'insurance_period',
      appliedInsuranceAmount: 'applied_insurance_amount',
      appliedPremium: 'applied_premium',
      premiumRate: 'premium_rate',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNoInner: 'string',
      applicant: 'string',
      insuredList: 'string',
      beneficiaryList: 'string',
      objectList: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      insurancePeriod: 'number',
      appliedInsuranceAmount: 'string',
      appliedPremium: 'string',
      premiumRate: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyEndorsementStrategyResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 承保申请结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SyncPolicyResultRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 投保申请号-外部，业务侧需保证唯一
  insuranceApplicationNo: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司项目代码
  insuranceProjectCode: string;
  // 保司方案代码
  insuranceOptionsCode: string;
  // 投保人信息(名称-memberName、证件号-certNo、证件类型-certType、手机号-memberMobileNo)
  applicant: string;
  // 被保人列表(可空)
  insuredList?: string;
  // 受益人列表(可空)
  beneficiaryList?: string;
  // 投保标的List，动态字段，根据险种所配置的标的传值
  objectList: string;
  // 保单号
  policyNo: string;
  // 保额，JSON格式
  insuranceAmount: string;
  // 保费,json格式
  // 
  insurancePremium: string;
  // 保险起期 yyyy-MM-dd HH:mm:ss
  insurancePeriodStart: string;
  // 保险止期 yyyy-MM-dd HH:mm:ss
  insurancePeriodEnd: string;
  // 电子保单URL
  policyUrl?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNo: 'insurance_application_no',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      applicant: 'applicant',
      insuredList: 'insured_list',
      beneficiaryList: 'beneficiary_list',
      objectList: 'object_list',
      policyNo: 'policy_no',
      insuranceAmount: 'insurance_amount',
      insurancePremium: 'insurance_premium',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      policyUrl: 'policy_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNo: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      applicant: 'string',
      insuredList: 'string',
      beneficiaryList: 'string',
      objectList: 'string',
      policyNo: 'string',
      insuranceAmount: 'string',
      insurancePremium: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      policyUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SyncPolicyResultResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 保单同步结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInsureResultRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 保险产品编码
  trustworthyValueInsuranceTypeCode: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 通知单号,投保申请时会返回
  noticeNo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceCompanyNo: 'insurance_company_no',
      noticeNo: 'notice_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceCompanyNo: 'string',
      noticeNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInsureResultResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 通知单号
  noticeNo?: string;
  // 付款状态
  paymentStatus?: string;
  // 保单号
  policyNo?: string;
  // 保额(人民币)
  insuranceAmount?: string;
  // 保费(人民币)
  insurancePremium?: string;
  // 保险起期
  effectDate?: string;
  // 保险止期
  expireDate?: string;
  // 电子保单URL
  outPolicyUrl?: string;
  // 投保申请号-外部
  insuranceApplicationNo?: string;
  // 交易流水号
  insuranceApplicationNoInner?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      noticeNo: 'notice_no',
      paymentStatus: 'payment_status',
      policyNo: 'policy_no',
      insuranceAmount: 'insurance_amount',
      insurancePremium: 'insurance_premium',
      effectDate: 'effect_date',
      expireDate: 'expire_date',
      outPolicyUrl: 'out_policy_url',
      insuranceApplicationNo: 'insurance_application_no',
      insuranceApplicationNoInner: 'insurance_application_no_inner',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      noticeNo: 'string',
      paymentStatus: 'string',
      policyNo: 'string',
      insuranceAmount: 'string',
      insurancePremium: 'string',
      effectDate: 'string',
      expireDate: 'string',
      outPolicyUrl: 'string',
      insuranceApplicationNo: 'string',
      insuranceApplicationNoInner: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyInsureTestRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // insurance_application_no
  insuranceApplicationNo: string;
  // insurance_company_no
  insuranceCompanyNo: string;
  // trustworthy_value_insurance_type_code
  trustworthyValueInsuranceTypeCode: string;
  // insurance_project_code
  insuranceProjectCode: string;
  // insurance_options_code
  insuranceOptionsCode: string;
  // applicant
  applicant: string;
  // insured_list
  insuredList?: string;
  // beneficiary_list
  beneficiaryList?: string;
  // insurance_period_start
  insurancePeriodStart: string;
  // insurance_period_end
  insurancePeriodEnd?: string;
  // applied_insurance_amount
  appliedInsuranceAmount: string;
  // insurance_period
  insurancePeriod?: string;
  // insured_object_list
  insuredObjectList?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceApplicationNo: 'insurance_application_no',
      insuranceCompanyNo: 'insurance_company_no',
      trustworthyValueInsuranceTypeCode: 'trustworthy_value_insurance_type_code',
      insuranceProjectCode: 'insurance_project_code',
      insuranceOptionsCode: 'insurance_options_code',
      applicant: 'applicant',
      insuredList: 'insured_list',
      beneficiaryList: 'beneficiary_list',
      insurancePeriodStart: 'insurance_period_start',
      insurancePeriodEnd: 'insurance_period_end',
      appliedInsuranceAmount: 'applied_insurance_amount',
      insurancePeriod: 'insurance_period',
      insuredObjectList: 'insured_object_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceApplicationNo: 'string',
      insuranceCompanyNo: 'string',
      trustworthyValueInsuranceTypeCode: 'string',
      insuranceProjectCode: 'string',
      insuranceOptionsCode: 'string',
      applicant: 'string',
      insuredList: 'string',
      beneficiaryList: 'string',
      insurancePeriodStart: 'string',
      insurancePeriodEnd: 'string',
      appliedInsuranceAmount: 'string',
      insurancePeriod: 'string',
      insuredObjectList: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ApplyInsureTestResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // biz_result
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SubmitInvestigateCaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 报案号 - 外部唯一ID
  reportNo: string;
  // 外部单据号
  outCaseNo: string;
  // 案件号
  policyNo?: string;
  // 委托的保司ID
  entrustInsuranceCompanyId: string;
  // 要求完成时间，时间戳
  investEndTime: number;
  // 委托联系人
  entrustName: string;
  // 委托联系人电话
  entrustTel: string;
  // 委托时间，时间戳
  entrustTime: number;
  // 出险人电话号码
  accidentTel: string;
  // 出险人姓名
  accidentName: string;
  // 出险人证件号
  accidentCardNo: string;
  // 出险人证件类型，10-身份证/11-户口本/13-军官证/17-港澳通行证/18-台湾通行证/51-护照/99-其他
  accidentCardType: string;
  // 出险经过
  accidentDesc: string;
  // 出险人地址中文名
  accidentAddressInfo: string;
  // 出险人详细住址
  accidentAddressDetail: string;
  // 出险日期，时间戳
  accidentTime: number;
  // 报案人电话号码
  reporterTel: string;
  // 报案人姓名
  reporterName: string;
  // 报案人证件号
  reporterCardNo: string;
  // 报案人证件类型，10-身份证/11-户口本/13-军官证/17-港澳通行证/18-台湾通行证/51-护照/99-其他
  reporterCardType: string;
  // 报案人与出险人的关系
  // 1本人，2配偶，3父母，4子女，5其他
  reporterRelationToAccident: string;
  // 报案时间，时间戳
  reportTime?: number;
  // 事故发生地址中文名，格式：省-市-区，如浙江省-杭州市-西湖区
  eventAddressInfo: string;
  // 事故发生详细地点
  eventAddressDetail: string;
  // 确诊医院
  confirmHospital: string;
  // 确诊医院地址信息，格式：省-市-区，如浙江省-杭州市-西湖区
  confirmHospitalAddressInfo: string;
  // 确诊疾病名称
  confirmIllnessName: string;
  // 产品大类 重疾或者医疗险
  productType: string;
  // 文件列表
  fileList: FileNode[];
  // 委托险种集合信息
  entrustGuaranteeProductList: EntrustGuaranteeProduct[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      reportNo: 'report_no',
      outCaseNo: 'out_case_no',
      policyNo: 'policy_no',
      entrustInsuranceCompanyId: 'entrust_insurance_company_id',
      investEndTime: 'invest_end_time',
      entrustName: 'entrust_name',
      entrustTel: 'entrust_tel',
      entrustTime: 'entrust_time',
      accidentTel: 'accident_tel',
      accidentName: 'accident_name',
      accidentCardNo: 'accident_card_no',
      accidentCardType: 'accident_card_type',
      accidentDesc: 'accident_desc',
      accidentAddressInfo: 'accident_address_info',
      accidentAddressDetail: 'accident_address_detail',
      accidentTime: 'accident_time',
      reporterTel: 'reporter_tel',
      reporterName: 'reporter_name',
      reporterCardNo: 'reporter_card_no',
      reporterCardType: 'reporter_card_type',
      reporterRelationToAccident: 'reporter_relation_to_accident',
      reportTime: 'report_time',
      eventAddressInfo: 'event_address_info',
      eventAddressDetail: 'event_address_detail',
      confirmHospital: 'confirm_hospital',
      confirmHospitalAddressInfo: 'confirm_hospital_address_info',
      confirmIllnessName: 'confirm_illness_name',
      productType: 'product_type',
      fileList: 'file_list',
      entrustGuaranteeProductList: 'entrust_guarantee_product_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      reportNo: 'string',
      outCaseNo: 'string',
      policyNo: 'string',
      entrustInsuranceCompanyId: 'string',
      investEndTime: 'number',
      entrustName: 'string',
      entrustTel: 'string',
      entrustTime: 'number',
      accidentTel: 'string',
      accidentName: 'string',
      accidentCardNo: 'string',
      accidentCardType: 'string',
      accidentDesc: 'string',
      accidentAddressInfo: 'string',
      accidentAddressDetail: 'string',
      accidentTime: 'number',
      reporterTel: 'string',
      reporterName: 'string',
      reporterCardNo: 'string',
      reporterCardType: 'string',
      reporterRelationToAccident: 'string',
      reportTime: 'number',
      eventAddressInfo: 'string',
      eventAddressDetail: 'string',
      confirmHospital: 'string',
      confirmHospitalAddressInfo: 'string',
      confirmIllnessName: 'string',
      productType: 'string',
      fileList: { 'type': 'array', 'itemType': FileNode },
      entrustGuaranteeProductList: { 'type': 'array', 'itemType': EntrustGuaranteeProduct },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SubmitInvestigateCaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryReverseCommissionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 案件号-外部唯一
  outCaseNo: string;
  // 委托的保司ID
  entrustInsuranceCompanyId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      outCaseNo: 'out_case_no',
      entrustInsuranceCompanyId: 'entrust_insurance_company_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      outCaseNo: 'string',
      entrustInsuranceCompanyId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryReverseCommissionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 回销结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetEmbedcardUrlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 险种编码
  insuranceTypeCode: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 嵌入式产品编码
  embedProductCode: string;
  // 是否需要询价
  isNeedInquiry: boolean;
  // 交易流水号，调用方生成的唯一编码，格式为 yyyyMMdd_身份标识_其他编码，系统会根据该流水号做防重、幂等判断逻辑。 yyyyMMdd请传递当前时间。 身份标识可自定义。 其他编码建议为随机值。 当极端场景中，系统会返回错误码为2222，客户端应该保持该流水号不变，并使用原来的请求再次发送请求，系统会根据幂等逻辑返回处理结果；
  tradeNo: string;
  // 方案名称
  schemeName: string;
  // 投保人
  applicant: Applicant;
  // 被保人
  insured: Insured;
  // 投保标的
  subjectInfo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceTypeCode: 'insurance_type_code',
      insuranceCompanyNo: 'insurance_company_no',
      embedProductCode: 'embed_product_code',
      isNeedInquiry: 'is_need_inquiry',
      tradeNo: 'trade_no',
      schemeName: 'scheme_name',
      applicant: 'applicant',
      insured: 'insured',
      subjectInfo: 'subject_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceTypeCode: 'string',
      insuranceCompanyNo: 'string',
      embedProductCode: 'string',
      isNeedInquiry: 'boolean',
      tradeNo: 'string',
      schemeName: 'string',
      applicant: Applicant,
      insured: Insured,
      subjectInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetEmbedcardUrlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 交易流水号
  tradeNo?: string;
  // 险种编码
  insuranceTypeCode?: string;
  // 保司编码
  insuranceCompanyNo?: string;
  // 嵌入式产品编码
  embedProductCode?: string;
  // 嵌入式产品URL地址
  embedProductUrl?: string;
  // 方案名称
  schemeName?: string;
  // 保费
  premium?: string;
  // 询价编码
  inquiryNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      tradeNo: 'trade_no',
      insuranceTypeCode: 'insurance_type_code',
      insuranceCompanyNo: 'insurance_company_no',
      embedProductCode: 'embed_product_code',
      embedProductUrl: 'embed_product_url',
      schemeName: 'scheme_name',
      premium: 'premium',
      inquiryNo: 'inquiry_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      tradeNo: 'string',
      insuranceTypeCode: 'string',
      insuranceCompanyNo: 'string',
      embedProductCode: 'string',
      embedProductUrl: 'string',
      schemeName: 'string',
      premium: 'string',
      inquiryNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class IssueEmbedcardPaysucRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 险种编码
  insuranceTypeCode: string;
  // 保司编码
  insuranceCompanyNo: string;
  // 嵌入式产品编码
  embedProductCode: string;
  // 交易流水号
  tradeNo: string;
  // 方案名称
  schemeName: string;
  // 保费，保留2位小数
  premium: string;
  // 保费支付渠道，01-支付宝、02-微信支付、03-银行卡支付、04-平台账户余额支付
  premiumPaymentChannel: string;
  // 保费支付流水号
  premiumPaymentNo: string;
  // 保费支付金额，保留2位小数
  premiumPaymentAmount: string;
  // 保费支付时间
  premiumPaymentTime: string;
  // 询价编码
  inquiryNo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      insuranceTypeCode: 'insurance_type_code',
      insuranceCompanyNo: 'insurance_company_no',
      embedProductCode: 'embed_product_code',
      tradeNo: 'trade_no',
      schemeName: 'scheme_name',
      premium: 'premium',
      premiumPaymentChannel: 'premium_payment_channel',
      premiumPaymentNo: 'premium_payment_no',
      premiumPaymentAmount: 'premium_payment_amount',
      premiumPaymentTime: 'premium_payment_time',
      inquiryNo: 'inquiry_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      insuranceTypeCode: 'string',
      insuranceCompanyNo: 'string',
      embedProductCode: 'string',
      tradeNo: 'string',
      schemeName: 'string',
      premium: 'string',
      premiumPaymentChannel: 'string',
      premiumPaymentNo: 'string',
      premiumPaymentAmount: 'string',
      premiumPaymentTime: 'string',
      inquiryNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class IssueEmbedcardPaysucResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 交易流水号
  tradeNo?: string;
  // 险种编码
  insuranceTypeCode?: string;
  // 保司编码
  insuranceCompanyNo?: string;
  // 嵌入式产品编码
  embedProductCode?: string;
  // 方案名称
  schemeName?: string;
  // 保险起期
  insureStart?: string;
  // 保险止期
  insureEnd?: string;
  // 保费，保留2位小数
  premium?: string;
  // 保额，保留2位小数
  amount?: string;
  // 询价编码
  inquiryNo?: string;
  // 保险凭证号
  voucherNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      tradeNo: 'trade_no',
      insuranceTypeCode: 'insurance_type_code',
      insuranceCompanyNo: 'insurance_company_no',
      embedProductCode: 'embed_product_code',
      schemeName: 'scheme_name',
      insureStart: 'insure_start',
      insureEnd: 'insure_end',
      premium: 'premium',
      amount: 'amount',
      inquiryNo: 'inquiry_no',
      voucherNo: 'voucher_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      tradeNo: 'string',
      insuranceTypeCode: 'string',
      insuranceCompanyNo: 'string',
      embedProductCode: 'string',
      schemeName: 'string',
      insureStart: 'string',
      insureEnd: 'string',
      premium: 'string',
      amount: 'string',
      inquiryNo: 'string',
      voucherNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetEmbedoemautoinsuranceUrlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 调用方生成的唯一编码，参考格式： yyyyMMdd_xxxxx，已接口请求的当前日期开头；
  requestNo: string;
  // 产品编码
  productCode: string;
  // 业务参数，json格式
  bizInfo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      productCode: 'product_code',
      bizInfo: 'biz_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      productCode: 'string',
      bizInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetEmbedoemautoinsuranceUrlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // url链接
  url?: string;
  // 请求流水号
  requestNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      url: 'url',
      requestNo: 'request_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      url: 'string',
      requestNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetRightplatformUrlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 权益申请编号
  rightApplyNo: string;
  // 申请额度，最多保留小数点后两位
  applyLimitAmount: string;
  // 数据授权方名称
  dataLicensor: string;
  // 回调场景方地址
  callbackUrl: string;
  // 产品编码
  productCode: string;
  // 用户姓名 加密后传输
  tbrName: string;
  // 用户手机号，加密 && 脱敏传输
  tbrPhone: string;
  // 身份证， 加密 && 脱敏传输
  tbrIdCard: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      rightApplyNo: 'right_apply_no',
      applyLimitAmount: 'apply_limit_amount',
      dataLicensor: 'data_licensor',
      callbackUrl: 'callback_url',
      productCode: 'product_code',
      tbrName: 'tbr_name',
      tbrPhone: 'tbr_phone',
      tbrIdCard: 'tbr_id_card',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      rightApplyNo: 'string',
      applyLimitAmount: 'string',
      dataLicensor: 'string',
      callbackUrl: 'string',
      productCode: 'string',
      tbrName: 'string',
      tbrPhone: 'string',
      tbrIdCard: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetRightplatformUrlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 权益申请编号
  rightApplyNo?: string;
  // 权益产品地址
  rightUrl?: string;
  // 两轮车延保险产品id
  // 
  productId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      rightApplyNo: 'right_apply_no',
      rightUrl: 'right_url',
      productId: 'product_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      rightApplyNo: 'string',
      rightUrl: 'string',
      productId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateRightplatformApplyinfoRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 申请权益编号
  rightApplyNo: string;
  // 申请额度
  applyLimitAmount: string;
  // 申请额度状态
  applyStatus: string;
  // 投保信息，json字符串
  applyInfo: string;
  // 产品编码
  productCode: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      rightApplyNo: 'right_apply_no',
      applyLimitAmount: 'apply_limit_amount',
      applyStatus: 'apply_status',
      applyInfo: 'apply_info',
      productCode: 'product_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      rightApplyNo: 'string',
      applyLimitAmount: 'string',
      applyStatus: 'string',
      applyInfo: 'string',
      productCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateRightplatformApplyinfoResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 申请权益编号
  rightApplyNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      rightApplyNo: 'right_apply_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      rightApplyNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestScenesubjectRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求流水号，每次请求不一样
  requestNo: string;
  // 权益流水号
  interestNo: string;
  // 产品编码
  productCode: string;
  // 申请审批额度，单位元
  applyLimitAmount?: string;
  // 申请额度审批状态
  applyLimitStatus: string;
  // 权益标的信息,JSON字符串
  interestSubjectInfo?: string;
  // 权益版本
  interestVersion?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      interestNo: 'interest_no',
      productCode: 'product_code',
      applyLimitAmount: 'apply_limit_amount',
      applyLimitStatus: 'apply_limit_status',
      interestSubjectInfo: 'interest_subject_info',
      interestVersion: 'interest_version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      interestNo: 'string',
      productCode: 'string',
      applyLimitAmount: 'string',
      applyLimitStatus: 'string',
      interestSubjectInfo: 'string',
      interestVersion: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestScenesubjectResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInterestSuppliersubjectRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 订单号
  orderNo: string;
  // 权益流水号
  interestNo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      orderNo: 'order_no',
      interestNo: 'interest_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      orderNo: 'string',
      interestNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInterestSuppliersubjectResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestSupplierpolicyRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求流水号，每次推送需要唯一
  requestNo: string;
  // 我方权益申请流水号
  interestNo: string;
  // 保单信息 json字符串
  policyInfo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      interestNo: 'interest_no',
      policyInfo: 'policy_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      interestNo: 'string',
      policyInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestSupplierpolicyResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetInterestUrlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 权益申请编号，重新提交需要不一样
  rightApplyNo: string;
  // 	
  // 申请额度，最多保留小数点后两位，单位元
  applyLimitAmount: string;
  // 	
  // 数据授权方名称
  dataLicensor: string;
  // 回调场景方地址
  callbackUrl?: string;
  // 权益产品编码，暂时固定
  productCode: string;
  // 用户姓名 明文
  tbrName: string;
  // 用户手机号，明文
  tbrPhone: string;
  // 用户身份证，明文
  tbrIdCard: string;
  // 场景方信息,JSON字符串
  sceneInfo?: string;
  // 权益版本
  interestVersion?: string;
  // 产品信息
  productInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      rightApplyNo: 'right_apply_no',
      applyLimitAmount: 'apply_limit_amount',
      dataLicensor: 'data_licensor',
      callbackUrl: 'callback_url',
      productCode: 'product_code',
      tbrName: 'tbr_name',
      tbrPhone: 'tbr_phone',
      tbrIdCard: 'tbr_id_card',
      sceneInfo: 'scene_info',
      interestVersion: 'interest_version',
      productInfo: 'product_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      rightApplyNo: 'string',
      applyLimitAmount: 'string',
      dataLicensor: 'string',
      callbackUrl: 'string',
      productCode: 'string',
      tbrName: 'string',
      tbrPhone: 'string',
      tbrIdCard: 'string',
      sceneInfo: 'string',
      interestVersion: 'string',
      productInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetInterestUrlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInterestSceneorderRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求流水号
  requestNo: string;
  // 我方权益申请流水号
  interestNo: string;
  // 产品编码
  productCode: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      interestNo: 'interest_no',
      productCode: 'product_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      interestNo: 'string',
      productCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryInterestSceneorderResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestSupplierorderRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求流水号，每次唯一
  requestNo: string;
  // 贵方订单号
  orderNo: string;
  // 我方权益编号
  interestNo: string;
  // 用户授权状态
  userPermitStatus: string;
  // 权益订单状态
  orderStatus: string;
  // 退款金额，单位元
  refundAmount?: string;
  // 退款时间
  refundTime?: string;
  // 公证状态
  notaryStatus?: string;
  // 支付时间
  paymentTime?: string;
  // 版本号
  interestVersion?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      orderNo: 'order_no',
      interestNo: 'interest_no',
      userPermitStatus: 'user_permit_status',
      orderStatus: 'order_status',
      refundAmount: 'refund_amount',
      refundTime: 'refund_time',
      notaryStatus: 'notary_status',
      paymentTime: 'payment_time',
      interestVersion: 'interest_version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      orderNo: 'string',
      interestNo: 'string',
      userPermitStatus: 'string',
      orderStatus: 'string',
      refundAmount: 'string',
      refundTime: 'string',
      notaryStatus: 'string',
      paymentTime: 'string',
      interestVersion: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyInterestSupplierorderResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // json字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveLeadMarketRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求流水号，全局唯一
  requestId: string;
  // 本次固定传LMKT_LEADS_TRANSFER
  productCode: string;
  // 业务参数，json
  bizContent: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      productCode: 'product_code',
      bizContent: 'biz_content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      productCode: 'string',
      bizContent: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveLeadMarketResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 返回结果
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetMarketingInsureurlRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求 id，做防重校验逻辑
  // 接口根据 requestId 做防重校验逻辑，若重复会报错
  requestId: string;
  // 产品编码
  productCode: string;
  // 保司编码
  channelCode: string;
  // 保司出单机构编码，若没有同保司编码
  issueOrg: string;
  // 保司产品编码
  channelProductCode: string;
  // 保险产品类型，枚举：
  // STANDARD（均分）
  // PREMIUM（大小均分）
  // GIFT_TRANSFER（赠转商）
  channelProductType: string;
  // 保险方案
  insurancePlan: string;
  // 一级渠道编码
  firstChannel: string;
  // 二级渠道编码
  secondChannel?: string;
  // 三级渠道/广告版位
  advertisingPosition?: string;
  // 设备类型/用户类型，枚举：
  // muid
  // oaid
  // caid
  // imei
  // idfa
  // userid
  deviceType: string;
  // 设备编号/用户编号
  deviceId: string;
  // 点击时间 yyyy-MM-dd HH:mm:ss
  clickTime: string;
  // 订单编号
  sceneOrderNo: string;
  // 投保人姓名
  applicantName?: string;
  // 投保人证件号
  applicantCertNo?: string;
  // 投保人联系方式
  applicantPhone?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      productCode: 'product_code',
      channelCode: 'channel_code',
      issueOrg: 'issue_org',
      channelProductCode: 'channel_product_code',
      channelProductType: 'channel_product_type',
      insurancePlan: 'insurance_plan',
      firstChannel: 'first_channel',
      secondChannel: 'second_channel',
      advertisingPosition: 'advertising_position',
      deviceType: 'device_type',
      deviceId: 'device_id',
      clickTime: 'click_time',
      sceneOrderNo: 'scene_order_no',
      applicantName: 'applicant_name',
      applicantCertNo: 'applicant_cert_no',
      applicantPhone: 'applicant_phone',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      productCode: 'string',
      channelCode: 'string',
      issueOrg: 'string',
      channelProductCode: 'string',
      channelProductType: 'string',
      insurancePlan: 'string',
      firstChannel: 'string',
      secondChannel: 'string',
      advertisingPosition: 'string',
      deviceType: 'string',
      deviceId: 'string',
      clickTime: 'string',
      sceneOrderNo: 'string',
      applicantName: 'string',
      applicantCertNo: 'string',
      applicantPhone: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetMarketingInsureurlResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求 id
  requestId?: string;
  // 一级渠道编码
  firstChannel?: string;
  // 二级渠道编码
  secondChannel?: string;
  // 三级渠道/广告版位
  advertisingPosition?: string;
  // 订单号
  sceneOrderNo?: string;
  // 特征编码
  clickId?: string;
  // 投保页面URL
  insureUrl?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
      firstChannel: 'first_channel',
      secondChannel: 'second_channel',
      advertisingPosition: 'advertising_position',
      sceneOrderNo: 'scene_order_no',
      clickId: 'click_id',
      insureUrl: 'insure_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
      firstChannel: 'string',
      secondChannel: 'string',
      advertisingPosition: 'string',
      sceneOrderNo: 'string',
      clickId: 'string',
      insureUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMarketingEventRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求 id，做防重校验逻辑
  // 接口根据 requestId 做防重校验逻辑，若重复会报错
  // 
  requestId: string;
  // 特征编码
  clickId: string;
  // 点击时间
  clickTime: string;
  // 事件类型，枚举：
  // RESERVATION_CHECK（留资）；
  // FIRST_PICK_FREE（领增）；
  // LOW_INSURANCE（低价险）；
  // HIGH_INSURANCE（高价险）；
  eventCode: string;
  // 事件完成时间（yyyy-MM-dd  HH:mm:ss）
  eventTime: string;
  // 一级渠道编码
  firstChannel: string;
  // 二级渠道编码
  secondChannel?: string;
  // 三级渠道/广告版位
  advertisingPosition?: string;
  // 业务字段，json格式
  eventInfo: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      clickId: 'click_id',
      clickTime: 'click_time',
      eventCode: 'event_code',
      eventTime: 'event_time',
      firstChannel: 'first_channel',
      secondChannel: 'second_channel',
      advertisingPosition: 'advertising_position',
      eventInfo: 'event_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      clickId: 'string',
      clickTime: 'string',
      eventCode: 'string',
      eventTime: 'string',
      firstChannel: 'string',
      secondChannel: 'string',
      advertisingPosition: 'string',
      eventInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMarketingEventResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求 id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMarketingPolicycancelRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求 id，做防重校验逻辑
  // 接口根据 requestId 做防重校验逻辑，若重复会报错
  requestId: string;
  // 保单号（可脱敏处理）
  policyNo: string;
  // 退保时间（yyyy-MM-dd  HH:mm:ss）
  cancelTime: string;
  // 保险止期（yyyy-MM-dd  HH:mm:ss）
  endTime: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      policyNo: 'policy_no',
      cancelTime: 'cancel_time',
      endTime: 'end_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      policyNo: 'string',
      cancelTime: 'string',
      endTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMarketingPolicycancelResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求 id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryLeadMarketRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 产品编码
  productCode: string;
  // 业务参数
  bizContent?: string;
  // 线索唯一编码
  leadId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productCode: 'product_code',
      bizContent: 'biz_content',
      leadId: 'lead_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productCode: 'string',
      bizContent: 'string',
      leadId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryLeadMarketResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // JSON字符串
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyAutoinsuranceEventRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 调用方生成的唯一编码，参考格式： yyyyMMdd_xxxxx，已接口请求的当前日期开头；
  requestNo: string;
  // 车架号
  vin: string;
  // 通知类型
  noticeType: string;
  // 投保类型
  insureType: string;
  // 发生时间yyyy-MM-dd HH:mm:ss
  happenTime: string;
  // 附加信息，{"samePerson":true}  将会是一个JSON对象，samePerson表示车牌人和投保人是否同一个人，后续可能还会加其它附加信息。
  extraInfo?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestNo: 'request_no',
      vin: 'vin',
      noticeType: 'notice_type',
      insureType: 'insure_type',
      happenTime: 'happen_time',
      extraInfo: 'extra_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestNo: 'string',
      vin: 'string',
      noticeType: 'string',
      insureType: 'string',
      happenTime: 'string',
      extraInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class NotifyAutoinsuranceEventResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求流水号
  requestNo?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestNo: 'request_no',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestNo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadMktFileRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 文件唯一id
  /**
   * @remarks
   * 待上传文件
   */
  fileObject?: Readable;
  /**
   * @remarks
   * 待上传文件名
   */
  fileObjectName?: string;
  fileId: string;
  // 业务入参json格式字符串
  bizContent?: string;
  // 请求id，每一次请求保持唯一，若重复，则报错；
  requestId: string;
  // 产品编码，蚂蚁分配
  productCode: string;
  // 数据类型，
  // 营销人群底包--MKT_AUD_SRC，
  // 营销人群托管底包--MKT_AUD_HOSTING_SRC
  dataType: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      bizContent: 'biz_content',
      requestId: 'request_id',
      productCode: 'product_code',
      dataType: 'data_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      bizContent: 'string',
      requestId: 'string',
      productCode: 'string',
      dataType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadMktFileResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktEffectRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 请求id，每一次请求保持唯一；若重复，则更新原数据；
  requestId: string;
  // 项目ID，待蚂蚁分配
  projectId: string;
  // 营销模式，AI_HANGUP_SMS("AI挂短")，
  // AI_OFFICIAL_ACCOUNT("AI公众号"),
  // BPO_WECHAT("BPO企微"),
  // AI_BPO("AI_BPO")
  marketingMode?: string;
  // 投保特征短链
  insureShortUrl?: string;
  // 加密类型：MD5，32位[小]
  encryptionType: string;
  // 加密用户标识
  encryptedUserId: string;
  // 应以识别当前用户点击投保页面的唯一标识
  landingVisitId: string;
  // 用户点击进入页面时间（格式：yyyy-MM-dd HH:mm:ss）
  clickTime?: string;
  // 事件完成时间（yyyy-MM-dd HH:mm:ss）
  eventTime: string;
  // 节点类型
  nodeType: string;
  // 节点详细信息
  nodeInfo?: string;
  // 产品 ID
  productId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      projectId: 'project_id',
      marketingMode: 'marketing_mode',
      insureShortUrl: 'insure_short_url',
      encryptionType: 'encryption_type',
      encryptedUserId: 'encrypted_user_id',
      landingVisitId: 'landing_visit_id',
      clickTime: 'click_time',
      eventTime: 'event_time',
      nodeType: 'node_type',
      nodeInfo: 'node_info',
      productId: 'product_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      projectId: 'string',
      marketingMode: 'string',
      insureShortUrl: 'string',
      encryptionType: 'string',
      encryptedUserId: 'string',
      landingVisitId: 'string',
      clickTime: 'string',
      eventTime: 'string',
      nodeType: 'string',
      nodeInfo: 'string',
      productId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackMktEffectResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 请求id
  requestId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveBusinessOpportunitiesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 全局唯一
  requestId: string;
  // 渠道编码
  channelCode: string;
  // 产品编码
  productCode: string;
  // 业务参数，json格式
  bizContent: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      requestId: 'request_id',
      channelCode: 'channel_code',
      productCode: 'product_code',
      bizContent: 'biz_content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      requestId: 'string',
      channelCode: 'string',
      productCode: 'string',
      bizContent: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ReceiveBusinessOpportunitiesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // {}，业务出参，详情见下方字段
  bizResult?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      bizResult: 'biz_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      bizResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateAntcloudGatewayxFileUploadRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  // 上传文件作用的openapi method
  apiCode: string;
  // 文件标签，多个标签;分割
  fileLabel?: string;
  // 自定义的文件元数据
  fileMetadata?: string;
  // 文件名，不传则随机生成文件名
  fileName?: string;
  // 文件的多媒体类型
  mimeType?: string;
  // 产品方的api归属集群，即productInstanceId
  apiCluster?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      apiCode: 'api_code',
      fileLabel: 'file_label',
      fileMetadata: 'file_metadata',
      fileName: 'file_name',
      mimeType: 'mime_type',
      apiCluster: 'api_cluster',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      apiCode: 'string',
      fileLabel: 'string',
      fileMetadata: 'string',
      fileName: 'string',
      mimeType: 'string',
      apiCluster: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateAntcloudGatewayxFileUploadResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 上传有效期
  expiredTime?: string;
  // 32位文件唯一id
  fileId?: string;
  // 放入http请求头里
  uploadHeaders?: XNameValuePair[];
  // 文件上传地址
  uploadUrl?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      expiredTime: 'expired_time',
      fileId: 'file_id',
      uploadHeaders: 'upload_headers',
      uploadUrl: 'upload_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      expiredTime: 'string',
      fileId: 'string',
      uploadHeaders: { 'type': 'array', 'itemType': XNameValuePair },
      uploadUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}


export default class Client {
  _endpoint: string;
  _regionId: string;
  _accessKeyId: string;
  _accessKeySecret: string;
  _protocol: string;
  _userAgent: string;
  _readTimeout: number;
  _connectTimeout: number;
  _httpProxy: string;
  _httpsProxy: string;
  _socks5Proxy: string;
  _socks5NetWork: string;
  _noProxy: string;
  _maxIdleConns: number;
  _securityToken: string;
  _maxIdleTimeMillis: number;
  _keepAliveDurationMillis: number;
  _maxRequests: number;
  _maxRequestsPerHost: number;

  /**
   * @remarks
   * Init client with Config
   * 
   * @param config - config contains the necessary information to create a client
   */
  constructor(config: Config) {
    if (Util.isUnset(config)) {
      throw $tea.newError({
        code: "ParameterMissing",
        message: "'config' can not be unset",
      });
    }

    this._accessKeyId = config.accessKeyId;
    this._accessKeySecret = config.accessKeySecret;
    this._securityToken = config.securityToken;
    this._endpoint = config.endpoint;
    this._protocol = config.protocol;
    this._userAgent = config.userAgent;
    this._readTimeout = Util.defaultNumber(config.readTimeout, 20000);
    this._connectTimeout = Util.defaultNumber(config.connectTimeout, 20000);
    this._httpProxy = config.httpProxy;
    this._httpsProxy = config.httpsProxy;
    this._noProxy = config.noProxy;
    this._socks5Proxy = config.socks5Proxy;
    this._socks5NetWork = config.socks5NetWork;
    this._maxIdleConns = Util.defaultNumber(config.maxIdleConns, 60000);
    this._maxIdleTimeMillis = Util.defaultNumber(config.maxIdleTimeMillis, 5);
    this._keepAliveDurationMillis = Util.defaultNumber(config.keepAliveDurationMillis, 5000);
    this._maxRequests = Util.defaultNumber(config.maxRequests, 100);
    this._maxRequestsPerHost = Util.defaultNumber(config.maxRequestsPerHost, 100);
  }

  /**
   * @remarks
   * Encapsulate the request and invoke the network
   * 
   * @param action - api name
   * @param protocol - http or https
   * @param method - e.g. GET
   * @param pathname - pathname of every api
   * @param request - which contains request params
   * @param runtime - which controls some details of call api, such as retry times
   * @returns the response
   */
  async doRequest(version: string, action: string, protocol: string, method: string, pathname: string, request: {[key: string]: any}, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<{[key: string]: any}> {
    let _runtime: { [key: string]: any } = {
      timeouted: "retry",
      readTimeout: Util.defaultNumber(runtime.readTimeout, this._readTimeout),
      connectTimeout: Util.defaultNumber(runtime.connectTimeout, this._connectTimeout),
      httpProxy: Util.defaultString(runtime.httpProxy, this._httpProxy),
      httpsProxy: Util.defaultString(runtime.httpsProxy, this._httpsProxy),
      noProxy: Util.defaultString(runtime.noProxy, this._noProxy),
      maxIdleConns: Util.defaultNumber(runtime.maxIdleConns, this._maxIdleConns),
      maxIdleTimeMillis: this._maxIdleTimeMillis,
      keepAliveDuration: this._keepAliveDurationMillis,
      maxRequests: this._maxRequests,
      maxRequestsPerHost: this._maxRequestsPerHost,
      retry: {
        retryable: runtime.autoretry,
        maxAttempts: Util.defaultNumber(runtime.maxAttempts, 3),
      },
      backoff: {
        policy: Util.defaultString(runtime.backoffPolicy, "no"),
        period: Util.defaultNumber(runtime.backoffPeriod, 1),
      },
      ignoreSSL: runtime.ignoreSSL,
    }

    let _lastRequest = null;
    let _now = Date.now();
    let _retryTimes = 0;
    while ($tea.allowRetry(_runtime['retry'], _retryTimes, _now)) {
      if (_retryTimes > 0) {
        let _backoffTime = $tea.getBackoffTime(_runtime['backoff'], _retryTimes);
        if (_backoffTime > 0) {
          await $tea.sleep(_backoffTime);
        }
      }

      _retryTimes = _retryTimes + 1;
      try {
        let request_ = new $tea.Request();
        request_.protocol = Util.defaultString(this._protocol, protocol);
        request_.method = method;
        request_.pathname = pathname;
        request_.query = {
          method: action,
          version: version,
          sign_type: "HmacSHA1",
          req_time: AntchainUtil.getTimestamp(),
          req_msg_id: AntchainUtil.getNonce(),
          access_key: this._accessKeyId,
          base_sdk_version: "TeaSDK-2.0",
          sdk_version: "1.13.9",
          _prod_code: "INSURANCE_SAAS",
          _prod_channel: "undefined",
        };
        if (!Util.empty(this._securityToken)) {
          request_.query["security_token"] = this._securityToken;
        }

        request_.headers = {
          host: Util.defaultString(this._endpoint, "openapi.antchain.antgroup.com"),
          'user-agent': Util.getUserAgent(this._userAgent),
          ...headers,
        };
        let tmp = Util.anyifyMapValue(RPCUtil.query(request));
        request_.body = new $tea.BytesReadable(Util.toFormString(tmp));
        request_.headers["content-type"] = "application/x-www-form-urlencoded";
        let signedParam = {
          ...request_.query,
          ...RPCUtil.query(request),
        };
        request_.query["sign"] = AntchainUtil.getSignature(signedParam, this._accessKeySecret);
        _lastRequest = request_;
        let response_ = await $tea.doAction(request_, _runtime);

        let raw = await Util.readAsString(response_.body);
        let obj = Util.parseJSON(raw);
        let res = Util.assertAsMap(obj);
        let resp = Util.assertAsMap(res["response"]);
        if (AntchainUtil.hasError(raw, this._accessKeySecret)) {
          throw $tea.newError({
            message: resp["result_msg"],
            data: resp,
            code: resp["result_code"],
          });
        }

        return resp;
      } catch (ex) {
        if ($tea.isRetryable(ex)) {
          continue;
        }
        throw ex;
      }
    }

    throw $tea.newUnretryableError(_lastRequest);
  }

  /**
   * @remarks
   * Description: 客户查询会话记录
   * Summary: 客户查询会话记录
   */
  async queryAasButleragentSession(request: QueryAasButleragentSessionRequest): Promise<QueryAasButleragentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryAasButleragentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 客户查询会话记录
   * Summary: 客户查询会话记录
   */
  async queryAasButleragentSessionEx(request: QueryAasButleragentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryAasButleragentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryAasButleragentSessionResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.butleragent.session.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryAasButleragentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 智能保顾完整方案url获取
   * Summary: 智能保顾完整方案url获取
   */
  async getAasButleragentPlanurl(request: GetAasButleragentPlanurlRequest): Promise<GetAasButleragentPlanurlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getAasButleragentPlanurlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能保顾完整方案url获取
   * Summary: 智能保顾完整方案url获取
   */
  async getAasButleragentPlanurlEx(request: GetAasButleragentPlanurlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetAasButleragentPlanurlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetAasButleragentPlanurlResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.butleragent.planurl.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetAasButleragentPlanurlResponse({}));
  }

  /**
   * @remarks
   * Description: 获取智能保顾会话聊天url
   * Summary: 获取智能保顾会话聊天url
   */
  async getAasButleragentChaturl(request: GetAasButleragentChaturlRequest): Promise<GetAasButleragentChaturlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getAasButleragentChaturlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 获取智能保顾会话聊天url
   * Summary: 获取智能保顾会话聊天url
   */
  async getAasButleragentChaturlEx(request: GetAasButleragentChaturlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetAasButleragentChaturlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetAasButleragentChaturlResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.butleragent.chaturl.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetAasButleragentChaturlResponse({}));
  }

  /**
   * @remarks
   * Description: 保险营销效果回传接口——媒体
   * Summary: 保险营销效果回传接口——媒体
   */
  async callbackMktLiveeffect(request: CallbackMktLiveeffectRequest): Promise<CallbackMktLiveeffectResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktLiveeffectEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险营销效果回传接口——媒体
   * Summary: 保险营销效果回传接口——媒体
   */
  async callbackMktLiveeffectEx(request: CallbackMktLiveeffectRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktLiveeffectResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktLiveeffectResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.liveeffect.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktLiveeffectResponse({}));
  }

  /**
   * @remarks
   * Description: 保险实时营销提交
   * Summary: 保险实时营销提交
   */
  async applyMktRealtimemkt(request: ApplyMktRealtimemktRequest): Promise<ApplyMktRealtimemktResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyMktRealtimemktEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险实时营销提交
   * Summary: 保险实时营销提交
   */
  async applyMktRealtimemktEx(request: ApplyMktRealtimemktRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyMktRealtimemktResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyMktRealtimemktResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.realtimemkt.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyMktRealtimemktResponse({}));
  }

  /**
   * @remarks
   * Description: 保司营销监测数据回传
   * Summary: 保司营销监测数据回传
   */
  async callbackMktMonitordata(request: CallbackMktMonitordataRequest): Promise<CallbackMktMonitordataResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktMonitordataEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保司营销监测数据回传
   * Summary: 保司营销监测数据回传
   */
  async callbackMktMonitordataEx(request: CallbackMktMonitordataRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktMonitordataResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktMonitordataResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.monitordata.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktMonitordataResponse({}));
  }

  /**
   * @remarks
   * Description: 理想蚂蚁保项目
   * Summary: 理想蚂蚁保项目
   */
  async notifyEmbedoemautoinsuranceEvent(request: NotifyEmbedoemautoinsuranceEventRequest): Promise<NotifyEmbedoemautoinsuranceEventResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyEmbedoemautoinsuranceEventEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 理想蚂蚁保项目
   * Summary: 理想蚂蚁保项目
   */
  async notifyEmbedoemautoinsuranceEventEx(request: NotifyEmbedoemautoinsuranceEventRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyEmbedoemautoinsuranceEventResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyEmbedoemautoinsuranceEventResponse>(await this.doRequest("1.0", "antcloud.insurance.embedoemautoinsurance.event.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyEmbedoemautoinsuranceEventResponse({}));
  }

  /**
   * @remarks
   * Description: 媒体点击统计数据回传
   * Summary: 媒体点击统计数据回传
   */
  async callbackMktMediastatisticaldata(request: CallbackMktMediastatisticaldataRequest): Promise<CallbackMktMediastatisticaldataResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktMediastatisticaldataEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 媒体点击统计数据回传
   * Summary: 媒体点击统计数据回传
   */
  async callbackMktMediastatisticaldataEx(request: CallbackMktMediastatisticaldataRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktMediastatisticaldataResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktMediastatisticaldataResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.mediastatisticaldata.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktMediastatisticaldataResponse({}));
  }

  /**
   * @remarks
   * Description: 营销效果节点数据（简版）
   * Summary: 营销效果节点数据（简版）
   */
  async callbackMktEffectsimple(request: CallbackMktEffectsimpleRequest): Promise<CallbackMktEffectsimpleResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktEffectsimpleEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 营销效果节点数据（简版）
   * Summary: 营销效果节点数据（简版）
   */
  async callbackMktEffectsimpleEx(request: CallbackMktEffectsimpleRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktEffectsimpleResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktEffectsimpleResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.effectsimple.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktEffectsimpleResponse({}));
  }

  /**
   * @remarks
   * Description: 保险营销服务商人群圈选
   * Summary: 保险营销服务商人群圈选
   */
  async applyMktserviceproviderAudiencecircle(request: ApplyMktserviceproviderAudiencecircleRequest): Promise<ApplyMktserviceproviderAudiencecircleResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyMktserviceproviderAudiencecircleEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险营销服务商人群圈选
   * Summary: 保险营销服务商人群圈选
   */
  async applyMktserviceproviderAudiencecircleEx(request: ApplyMktserviceproviderAudiencecircleRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyMktserviceproviderAudiencecircleResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyMktserviceproviderAudiencecircleResponse>(await this.doRequest("1.0", "antcloud.insurance.mktserviceprovider.audiencecircle.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyMktserviceproviderAudiencecircleResponse({}));
  }

  /**
   * @remarks
   * Description: 银行卡活跃度查询
   * Summary: 银行卡活跃度查询
   */
  async queryAasBankcardLiveness(request: QueryAasBankcardLivenessRequest): Promise<QueryAasBankcardLivenessResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryAasBankcardLivenessEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 银行卡活跃度查询
   * Summary: 银行卡活跃度查询
   */
  async queryAasBankcardLivenessEx(request: QueryAasBankcardLivenessRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryAasBankcardLivenessResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryAasBankcardLivenessResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryAasBankcardLivenessResponse({}));
  }

  /**
   * @remarks
   * Description: 付款后数据回传
   * Summary: 付款后数据回传
   */
  async callbackAasBankcardLiveness(request: CallbackAasBankcardLivenessRequest): Promise<CallbackAasBankcardLivenessResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackAasBankcardLivenessEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 付款后数据回传
   * Summary: 付款后数据回传
   */
  async callbackAasBankcardLivenessEx(request: CallbackAasBankcardLivenessRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackAasBankcardLivenessResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackAasBankcardLivenessResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackAasBankcardLivenessResponse({}));
  }

  /**
   * @remarks
   * Description: 银行卡活跃度查询
   * Summary: 银行卡活跃度查询
   */
  async queryAasDataBankcardliveness(request: QueryAasDataBankcardlivenessRequest): Promise<QueryAasDataBankcardlivenessResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryAasDataBankcardlivenessEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 银行卡活跃度查询
   * Summary: 银行卡活跃度查询
   */
  async queryAasDataBankcardlivenessEx(request: QueryAasDataBankcardlivenessRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryAasDataBankcardlivenessResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryAasDataBankcardlivenessResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryAasDataBankcardlivenessResponse({}));
  }

  /**
   * @remarks
   * Description: 付款后数据回传
   * Summary: 付款后数据回传
   */
  async callbackAasDataBankcardliveness(request: CallbackAasDataBankcardlivenessRequest): Promise<CallbackAasDataBankcardlivenessResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackAasDataBankcardlivenessEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 付款后数据回传
   * Summary: 付款后数据回传
   */
  async callbackAasDataBankcardlivenessEx(request: CallbackAasDataBankcardlivenessRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackAasDataBankcardlivenessResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackAasDataBankcardlivenessResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackAasDataBankcardlivenessResponse({}));
  }

  /**
   * @remarks
   * Description: 付款后数据回传v2-含第四期至第十三期扣款字段
   * Summary: 付款后数据回传v2-含第四期至第十三期扣款字段
   */
  async v2AasDataBankcardlivenessCallback(request: V2AasDataBankcardlivenessCallbackRequest): Promise<V2AasDataBankcardlivenessCallbackResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.v2AasDataBankcardlivenessCallbackEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 付款后数据回传v2-含第四期至第十三期扣款字段
   * Summary: 付款后数据回传v2-含第四期至第十三期扣款字段
   */
  async v2AasDataBankcardlivenessCallbackEx(request: V2AasDataBankcardlivenessCallbackRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<V2AasDataBankcardlivenessCallbackResponse> {
    Util.validateModel(request);
    return $tea.cast<V2AasDataBankcardlivenessCallbackResponse>(await this.doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback.v2", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new V2AasDataBankcardlivenessCallbackResponse({}));
  }

  /**
   * @remarks
   * Description: 营销人群底包析出结果查询
   * Summary: 营销人群底包析出结果查询
   */
  async getMktExtresulturl(request: GetMktExtresulturlRequest): Promise<GetMktExtresulturlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getMktExtresulturlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 营销人群底包析出结果查询
   * Summary: 营销人群底包析出结果查询
   */
  async getMktExtresulturlEx(request: GetMktExtresulturlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetMktExtresulturlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetMktExtresulturlResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.extresulturl.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetMktExtresulturlResponse({}));
  }

  /**
   * @remarks
   * Description: 商机接收-既往症人群评分-对客
   * Summary: 商机接收-既往症人群评分-对客
   */
  async receiveLeadOpportunities(request: ReceiveLeadOpportunitiesRequest): Promise<ReceiveLeadOpportunitiesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.receiveLeadOpportunitiesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 商机接收-既往症人群评分-对客
   * Summary: 商机接收-既往症人群评分-对客
   */
  async receiveLeadOpportunitiesEx(request: ReceiveLeadOpportunitiesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ReceiveLeadOpportunitiesResponse> {
    if (!Util.isUnset(request.fileObject)) {
      let uploadReq = new CreateAntcloudGatewayxFileUploadRequest({
        authToken: request.authToken,
        apiCode: "antcloud.insurance.lead.opportunities.receive",
        fileName: request.fileObjectName,
      });
      let uploadResp = await this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
      if (!AntchainUtil.isSuccess(uploadResp.resultCode, "ok")) {
        let receiveLeadOpportunitiesResponse = new ReceiveLeadOpportunitiesResponse({
          reqMsgId: uploadResp.reqMsgId,
          resultCode: uploadResp.resultCode,
          resultMsg: uploadResp.resultMsg,
        });
        return receiveLeadOpportunitiesResponse;
      }

      let uploadHeaders = AntchainUtil.parseUploadHeaders(uploadResp.uploadHeaders);
      await AntchainUtil.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
      request.fileId = uploadResp.fileId;
      request.fileObject = null;
    }

    Util.validateModel(request);
    return $tea.cast<ReceiveLeadOpportunitiesResponse>(await this.doRequest("1.0", "antcloud.insurance.lead.opportunities.receive", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ReceiveLeadOpportunitiesResponse({}));
  }

  /**
   * @remarks
   * Description: 既往症线索供给方评分结果文件回传
   * Summary: 既往症线索供给方评分结果文件回传
   */
  async postbackLeadReceive(request: PostbackLeadReceiveRequest): Promise<PostbackLeadReceiveResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.postbackLeadReceiveEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 既往症线索供给方评分结果文件回传
   * Summary: 既往症线索供给方评分结果文件回传
   */
  async postbackLeadReceiveEx(request: PostbackLeadReceiveRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<PostbackLeadReceiveResponse> {
    if (!Util.isUnset(request.fileObject)) {
      let uploadReq = new CreateAntcloudGatewayxFileUploadRequest({
        authToken: request.authToken,
        apiCode: "antcloud.insurance.lead.receive.postback",
        fileName: request.fileObjectName,
      });
      let uploadResp = await this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
      if (!AntchainUtil.isSuccess(uploadResp.resultCode, "ok")) {
        let postbackLeadReceiveResponse = new PostbackLeadReceiveResponse({
          reqMsgId: uploadResp.reqMsgId,
          resultCode: uploadResp.resultCode,
          resultMsg: uploadResp.resultMsg,
        });
        return postbackLeadReceiveResponse;
      }

      let uploadHeaders = AntchainUtil.parseUploadHeaders(uploadResp.uploadHeaders);
      await AntchainUtil.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
      request.fileId = uploadResp.fileId;
      request.fileObject = null;
    }

    Util.validateModel(request);
    return $tea.cast<PostbackLeadReceiveResponse>(await this.doRequest("1.0", "antcloud.insurance.lead.receive.postback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new PostbackLeadReceiveResponse({}));
  }

  /**
   * @remarks
   * Description: 寿险-营销效果回传
   * Summary: 寿险-营销效果回传
   */
  async callbackMktLifeeffect(request: CallbackMktLifeeffectRequest): Promise<CallbackMktLifeeffectResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktLifeeffectEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 寿险-营销效果回传
   * Summary: 寿险-营销效果回传
   */
  async callbackMktLifeeffectEx(request: CallbackMktLifeeffectRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktLifeeffectResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktLifeeffectResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.lifeeffect.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktLifeeffectResponse({}));
  }

  /**
   * @remarks
   * Description: 寿险营销线索登记
   * Summary: 寿险营销线索登记
   */
  async notifyMktLifelead(request: NotifyMktLifeleadRequest): Promise<NotifyMktLifeleadResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyMktLifeleadEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 寿险营销线索登记
   * Summary: 寿险营销线索登记
   */
  async notifyMktLifeleadEx(request: NotifyMktLifeleadRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyMktLifeleadResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyMktLifeleadResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.lifelead.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyMktLifeleadResponse({}));
  }

  /**
   * @remarks
   * Description: 接收外部服务商外呼回执
   * Summary: 接收外部服务商外呼回执
   */
  async receiptMktLifelead(request: ReceiptMktLifeleadRequest): Promise<ReceiptMktLifeleadResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.receiptMktLifeleadEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 接收外部服务商外呼回执
   * Summary: 接收外部服务商外呼回执
   */
  async receiptMktLifeleadEx(request: ReceiptMktLifeleadRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ReceiptMktLifeleadResponse> {
    Util.validateModel(request);
    return $tea.cast<ReceiptMktLifeleadResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.lifelead.receipt", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ReceiptMktLifeleadResponse({}));
  }

  /**
   * @remarks
   * Description: 寿险营销线索登记
   * Summary: 寿险营销线索登记
   */
  async registerMktLifelead(request: RegisterMktLifeleadRequest): Promise<RegisterMktLifeleadResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.registerMktLifeleadEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 寿险营销线索登记
   * Summary: 寿险营销线索登记
   */
  async registerMktLifeleadEx(request: RegisterMktLifeleadRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<RegisterMktLifeleadResponse> {
    Util.validateModel(request);
    return $tea.cast<RegisterMktLifeleadResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.lifelead.register", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new RegisterMktLifeleadResponse({}));
  }

  /**
   * @remarks
   * Description: 保险询报价结果查询
   * Summary: 保险询报价结果查询
   */
  async queryInquiry(request: QueryInquiryRequest): Promise<QueryInquiryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryInquiryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险询报价结果查询
   * Summary: 保险询报价结果查询
   */
  async queryInquiryEx(request: QueryInquiryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryInquiryResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryInquiryResponse>(await this.doRequest("1.0", "antcloud.insurance.inquiry.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryInquiryResponse({}));
  }

  /**
   * @remarks
   * Description: 保险产品询价
   * Summary: 保险产品询价
   */
  async submitInquiry(request: SubmitInquiryRequest): Promise<SubmitInquiryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.submitInquiryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险产品询价
   * Summary: 保险产品询价
   */
  async submitInquiryEx(request: SubmitInquiryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SubmitInquiryResponse> {
    Util.validateModel(request);
    return $tea.cast<SubmitInquiryResponse>(await this.doRequest("1.0", "antcloud.insurance.inquiry.submit", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SubmitInquiryResponse({}));
  }

  /**
   * @remarks
   * Description: 历史灾害查询
   * Summary: 历史灾害数据查询
   */
  async queryDataDisaster(request: QueryDataDisasterRequest): Promise<QueryDataDisasterResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryDataDisasterEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 历史灾害查询
   * Summary: 历史灾害数据查询
   */
  async queryDataDisasterEx(request: QueryDataDisasterRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryDataDisasterResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryDataDisasterResponse>(await this.doRequest("1.0", "antcloud.insurance.data.disaster.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryDataDisasterResponse({}));
  }

  /**
   * @remarks
   * Description: 实时天气预警
   * Summary: 实时天气预警
   */
  async queryDataWeather(request: QueryDataWeatherRequest): Promise<QueryDataWeatherResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryDataWeatherEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 实时天气预警
   * Summary: 实时天气预警
   */
  async queryDataWeatherEx(request: QueryDataWeatherRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryDataWeatherResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryDataWeatherResponse>(await this.doRequest("1.0", "antcloud.insurance.data.weather.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryDataWeatherResponse({}));
  }

  /**
   * @remarks
   * Description: 报价接口同步接口
   * Summary: 报价接口同步接口
   */
  async syncQuote(request: SyncQuoteRequest): Promise<SyncQuoteResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.syncQuoteEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 报价接口同步接口
   * Summary: 报价接口同步接口
   */
  async syncQuoteEx(request: SyncQuoteRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SyncQuoteResponse> {
    Util.validateModel(request);
    return $tea.cast<SyncQuoteResponse>(await this.doRequest("1.0", "antcloud.insurance.quote.sync", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SyncQuoteResponse({}));
  }

  /**
   * @remarks
   * Description: 承保自核申请接口
   * Summary: 承保自核申请接口
   */
  async applyUnderwriting(request: ApplyUnderwritingRequest): Promise<ApplyUnderwritingResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyUnderwritingEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 承保自核申请接口
   * Summary: 承保自核申请接口
   */
  async applyUnderwritingEx(request: ApplyUnderwritingRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyUnderwritingResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyUnderwritingResponse>(await this.doRequest("1.0", "antcloud.insurance.underwriting.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyUnderwritingResponse({}));
  }

  /**
   * @remarks
   * Description: 承保自核结果查询接口
   * Summary: 承保自核结果查询接口
   */
  async queryUnderwriting(request: QueryUnderwritingRequest): Promise<QueryUnderwritingResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryUnderwritingEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 承保自核结果查询接口
   * Summary: 承保自核结果查询接口
   */
  async queryUnderwritingEx(request: QueryUnderwritingRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryUnderwritingResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryUnderwritingResponse>(await this.doRequest("1.0", "antcloud.insurance.underwriting.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryUnderwritingResponse({}));
  }

  /**
   * @remarks
   * Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
   * Summary: 保险科技保单附件查询接口
   */
  async queryPolicyFile(request: QueryPolicyFileRequest): Promise<QueryPolicyFileResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryPolicyFileEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
   * Summary: 保险科技保单附件查询接口
   */
  async queryPolicyFileEx(request: QueryPolicyFileRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryPolicyFileResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryPolicyFileResponse>(await this.doRequest("1.0", "antcloud.insurance.policy.file.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryPolicyFileResponse({}));
  }

  /**
   * @remarks
   * Description: 保险SaaS投保申请接口
   * Summary: 投保申请接口
   */
  async applyInsure(request: ApplyInsureRequest): Promise<ApplyInsureResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyInsureEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险SaaS投保申请接口
   * Summary: 投保申请接口
   */
  async applyInsureEx(request: ApplyInsureRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyInsureResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyInsureResponse>(await this.doRequest("1.0", "antcloud.insurance.insure.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyInsureResponse({}));
  }

  /**
   * @remarks
   * Description: 保单结果同步，注意：基于投保信息的保单结果同步。
   * Summary: 保单结果同步（依赖投保申请）
   */
  async notifyPolicyResult(request: NotifyPolicyResultRequest): Promise<NotifyPolicyResultResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyPolicyResultEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保单结果同步，注意：基于投保信息的保单结果同步。
   * Summary: 保单结果同步（依赖投保申请）
   */
  async notifyPolicyResultEx(request: NotifyPolicyResultRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyPolicyResultResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyPolicyResultResponse>(await this.doRequest("1.0", "antcloud.insurance.policy.result.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyPolicyResultResponse({}));
  }

  /**
   * @remarks
   * Description: 报案接口
   * Summary: 保险科技 报案接口
   */
  async applyClaim(request: ApplyClaimRequest): Promise<ApplyClaimResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyClaimEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 报案接口
   * Summary: 保险科技 报案接口
   */
  async applyClaimEx(request: ApplyClaimRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyClaimResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyClaimResponse>(await this.doRequest("1.0", "antcloud.insurance.claim.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyClaimResponse({}));
  }

  /**
   * @remarks
   * Description: 报案撤销（场景端）
   * Summary: 报案撤销（场景端）
   */
  async cancelClaim(request: CancelClaimRequest): Promise<CancelClaimResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.cancelClaimEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 报案撤销（场景端）
   * Summary: 报案撤销（场景端）
   */
  async cancelClaimEx(request: CancelClaimRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CancelClaimResponse> {
    Util.validateModel(request);
    return $tea.cast<CancelClaimResponse>(await this.doRequest("1.0", "antcloud.insurance.claim.cancel", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CancelClaimResponse({}));
  }

  /**
   * @remarks
   * Description: 报案材料更新（场景端）
   * Summary: 报案材料更新（场景端）
   */
  async updateClaimMaterial(request: UpdateClaimMaterialRequest): Promise<UpdateClaimMaterialResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateClaimMaterialEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 报案材料更新（场景端）
   * Summary: 报案材料更新（场景端）
   */
  async updateClaimMaterialEx(request: UpdateClaimMaterialRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateClaimMaterialResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateClaimMaterialResponse>(await this.doRequest("1.0", "antcloud.insurance.claim.material.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateClaimMaterialResponse({}));
  }

  /**
   * @remarks
   * Description: 理赔结果确认（场景端）
   * Summary: 理赔结果确认（场景端）
   */
  async confirmClaimSettle(request: ConfirmClaimSettleRequest): Promise<ConfirmClaimSettleResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.confirmClaimSettleEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 理赔结果确认（场景端）
   * Summary: 理赔结果确认（场景端）
   */
  async confirmClaimSettleEx(request: ConfirmClaimSettleRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ConfirmClaimSettleResponse> {
    Util.validateModel(request);
    return $tea.cast<ConfirmClaimSettleResponse>(await this.doRequest("1.0", "antcloud.insurance.claim.settle.confirm", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ConfirmClaimSettleResponse({}));
  }

  /**
   * @remarks
   * Description: 理赔结案通知（保司端）
   * Summary: 理赔结案通知（保司端）
   */
  async finishClaimSettle(request: FinishClaimSettleRequest): Promise<FinishClaimSettleResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.finishClaimSettleEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 理赔结案通知（保司端）
   * Summary: 理赔结案通知（保司端）
   */
  async finishClaimSettleEx(request: FinishClaimSettleRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<FinishClaimSettleResponse> {
    Util.validateModel(request);
    return $tea.cast<FinishClaimSettleResponse>(await this.doRequest("1.0", "antcloud.insurance.claim.settle.finish", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new FinishClaimSettleResponse({}));
  }

  /**
   * @remarks
   * Description: 保险批改自核接口
   * Summary: 保险批改自核接口
   */
  async applyEndorsementStrategy(request: ApplyEndorsementStrategyRequest): Promise<ApplyEndorsementStrategyResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyEndorsementStrategyEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险批改自核接口
   * Summary: 保险批改自核接口
   */
  async applyEndorsementStrategyEx(request: ApplyEndorsementStrategyRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyEndorsementStrategyResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyEndorsementStrategyResponse>(await this.doRequest("1.0", "antcloud.insurance.endorsement.strategy.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyEndorsementStrategyResponse({}));
  }

  /**
   * @remarks
   * Description: 保单信息离线同步
   * Summary: 保单信息离线同步
   */
  async syncPolicyResult(request: SyncPolicyResultRequest): Promise<SyncPolicyResultResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.syncPolicyResultEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保单信息离线同步
   * Summary: 保单信息离线同步
   */
  async syncPolicyResultEx(request: SyncPolicyResultRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SyncPolicyResultResponse> {
    Util.validateModel(request);
    return $tea.cast<SyncPolicyResultResponse>(await this.doRequest("1.0", "antcloud.insurance.policy.result.sync", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SyncPolicyResultResponse({}));
  }

  /**
   * @remarks
   * Description: 基于通知单号查询保险投保结果
   * Summary: 保险投保结果查询
   */
  async queryInsureResult(request: QueryInsureResultRequest): Promise<QueryInsureResultResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryInsureResultEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 基于通知单号查询保险投保结果
   * Summary: 保险投保结果查询
   */
  async queryInsureResultEx(request: QueryInsureResultRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryInsureResultResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryInsureResultResponse>(await this.doRequest("1.0", "antcloud.insurance.insure.result.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryInsureResultResponse({}));
  }

  /**
   * @remarks
   * Description: 投保测试接口
   * Summary: 投保测试接口
   */
  async applyInsureTest(request: ApplyInsureTestRequest): Promise<ApplyInsureTestResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.applyInsureTestEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 投保测试接口
   * Summary: 投保测试接口
   */
  async applyInsureTestEx(request: ApplyInsureTestRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ApplyInsureTestResponse> {
    Util.validateModel(request);
    return $tea.cast<ApplyInsureTestResponse>(await this.doRequest("1.0", "antcloud.insurance.insure.test.apply", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ApplyInsureTestResponse({}));
  }

  /**
   * @remarks
   * Description: 本接口用于调查报案数据的提交
   * Summary: 调查报案提交接口
   */
  async submitInvestigateCase(request: SubmitInvestigateCaseRequest): Promise<SubmitInvestigateCaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.submitInvestigateCaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 本接口用于调查报案数据的提交
   * Summary: 调查报案提交接口
   */
  async submitInvestigateCaseEx(request: SubmitInvestigateCaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SubmitInvestigateCaseResponse> {
    Util.validateModel(request);
    return $tea.cast<SubmitInvestigateCaseResponse>(await this.doRequest("1.0", "antcloud.insurance.investigate.case.submit", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SubmitInvestigateCaseResponse({}));
  }

  /**
   * @remarks
   * Description: 回销结果查询接口
   * Summary: 回销结果查询接口
   */
  async queryReverseCommission(request: QueryReverseCommissionRequest): Promise<QueryReverseCommissionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryReverseCommissionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 回销结果查询接口
   * Summary: 回销结果查询接口
   */
  async queryReverseCommissionEx(request: QueryReverseCommissionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryReverseCommissionResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryReverseCommissionResponse>(await this.doRequest("1.0", "antcloud.insurance.reverse.commission.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryReverseCommissionResponse({}));
  }

  /**
   * @remarks
   * Description: 嵌入式保险服务卡片url链接获取
   * Summary: 嵌入式保险服务卡片url链接获取
   */
  async getEmbedcardUrl(request: GetEmbedcardUrlRequest): Promise<GetEmbedcardUrlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getEmbedcardUrlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 嵌入式保险服务卡片url链接获取
   * Summary: 嵌入式保险服务卡片url链接获取
   */
  async getEmbedcardUrlEx(request: GetEmbedcardUrlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetEmbedcardUrlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetEmbedcardUrlResponse>(await this.doRequest("1.0", "antcloud.insurance.embedcard.url.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetEmbedcardUrlResponse({}));
  }

  /**
   * @remarks
   * Description: 嵌入式保险服务打款成功出单接口
   * Summary: 嵌入式保险服务打款成功出单接口
   */
  async issueEmbedcardPaysuc(request: IssueEmbedcardPaysucRequest): Promise<IssueEmbedcardPaysucResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.issueEmbedcardPaysucEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 嵌入式保险服务打款成功出单接口
   * Summary: 嵌入式保险服务打款成功出单接口
   */
  async issueEmbedcardPaysucEx(request: IssueEmbedcardPaysucRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<IssueEmbedcardPaysucResponse> {
    Util.validateModel(request);
    return $tea.cast<IssueEmbedcardPaysucResponse>(await this.doRequest("1.0", "antcloud.insurance.embedcard.paysuc.issue", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new IssueEmbedcardPaysucResponse({}));
  }

  /**
   * @remarks
   * Description: 嵌入式主机厂车险url链接获取
   * Summary: 嵌入式主机厂车险url链接获取
   */
  async getEmbedoemautoinsuranceUrl(request: GetEmbedoemautoinsuranceUrlRequest): Promise<GetEmbedoemautoinsuranceUrlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getEmbedoemautoinsuranceUrlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 嵌入式主机厂车险url链接获取
   * Summary: 嵌入式主机厂车险url链接获取
   */
  async getEmbedoemautoinsuranceUrlEx(request: GetEmbedoemautoinsuranceUrlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetEmbedoemautoinsuranceUrlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetEmbedoemautoinsuranceUrlResponse>(await this.doRequest("1.0", "antcloud.insurance.embedoemautoinsurance.url.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetEmbedoemautoinsuranceUrlResponse({}));
  }

  /**
   * @remarks
   * Description: 场景方获取权益链接 
   * Summary: 场景方获取权益链接
   */
  async getRightplatformUrl(request: GetRightplatformUrlRequest): Promise<GetRightplatformUrlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getRightplatformUrlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 场景方获取权益链接 
   * Summary: 场景方获取权益链接
   */
  async getRightplatformUrlEx(request: GetRightplatformUrlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetRightplatformUrlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetRightplatformUrlResponse>(await this.doRequest("1.0", "antcloud.insurance.rightplatform.url.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetRightplatformUrlResponse({}));
  }

  /**
   * @remarks
   * Description: 更新申请额度状态&投保人信息
   * Summary: 更新申请额度状态&投保人信息
   */
  async updateRightplatformApplyinfo(request: UpdateRightplatformApplyinfoRequest): Promise<UpdateRightplatformApplyinfoResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateRightplatformApplyinfoEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 更新申请额度状态&投保人信息
   * Summary: 更新申请额度状态&投保人信息
   */
  async updateRightplatformApplyinfoEx(request: UpdateRightplatformApplyinfoRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateRightplatformApplyinfoResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateRightplatformApplyinfoResponse>(await this.doRequest("1.0", "antcloud.insurance.rightplatform.applyinfo.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateRightplatformApplyinfoResponse({}));
  }

  /**
   * @remarks
   * Description: 场景方标的信息通知
   * Summary: 场景方标的信息通知
   */
  async notifyInterestScenesubject(request: NotifyInterestScenesubjectRequest): Promise<NotifyInterestScenesubjectResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyInterestScenesubjectEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 场景方标的信息通知
   * Summary: 场景方标的信息通知
   */
  async notifyInterestScenesubjectEx(request: NotifyInterestScenesubjectRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyInterestScenesubjectResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyInterestScenesubjectResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.scenesubject.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyInterestScenesubjectResponse({}));
  }

  /**
   * @remarks
   * Description: 权益服务商标的信息查询
   * Summary: 权益服务商标的信息查询
   */
  async queryInterestSuppliersubject(request: QueryInterestSuppliersubjectRequest): Promise<QueryInterestSuppliersubjectResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryInterestSuppliersubjectEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 权益服务商标的信息查询
   * Summary: 权益服务商标的信息查询
   */
  async queryInterestSuppliersubjectEx(request: QueryInterestSuppliersubjectRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryInterestSuppliersubjectResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryInterestSuppliersubjectResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.suppliersubject.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryInterestSuppliersubjectResponse({}));
  }

  /**
   * @remarks
   * Description: 权益服务商投保后通知保单信息
   * Summary: 权益服务商投保后通知保单信息
   */
  async notifyInterestSupplierpolicy(request: NotifyInterestSupplierpolicyRequest): Promise<NotifyInterestSupplierpolicyResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyInterestSupplierpolicyEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 权益服务商投保后通知保单信息
   * Summary: 权益服务商投保后通知保单信息
   */
  async notifyInterestSupplierpolicyEx(request: NotifyInterestSupplierpolicyRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyInterestSupplierpolicyResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyInterestSupplierpolicyResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.supplierpolicy.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyInterestSupplierpolicyResponse({}));
  }

  /**
   * @remarks
   * Description: 场景方获取权益链接
   * Summary: 场景方获取权益链接
   */
  async getInterestUrl(request: GetInterestUrlRequest): Promise<GetInterestUrlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getInterestUrlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 场景方获取权益链接
   * Summary: 场景方获取权益链接
   */
  async getInterestUrlEx(request: GetInterestUrlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetInterestUrlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetInterestUrlResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.url.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetInterestUrlResponse({}));
  }

  /**
   * @remarks
   * Description: 场景方订单信息查询
   * Summary: 场景方订单信息查询
   */
  async queryInterestSceneorder(request: QueryInterestSceneorderRequest): Promise<QueryInterestSceneorderResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryInterestSceneorderEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 场景方订单信息查询
   * Summary: 场景方订单信息查询
   */
  async queryInterestSceneorderEx(request: QueryInterestSceneorderRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryInterestSceneorderResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryInterestSceneorderResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.sceneorder.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryInterestSceneorderResponse({}));
  }

  /**
   * @remarks
   * Description: 权益服务商订单状态通知
   * Summary: 权益服务商订单状态通知
   */
  async notifyInterestSupplierorder(request: NotifyInterestSupplierorderRequest): Promise<NotifyInterestSupplierorderResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyInterestSupplierorderEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 权益服务商订单状态通知
   * Summary: 权益服务商订单状态通知
   */
  async notifyInterestSupplierorderEx(request: NotifyInterestSupplierorderRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyInterestSupplierorderResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyInterestSupplierorderResponse>(await this.doRequest("1.0", "antcloud.insurance.interest.supplierorder.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyInterestSupplierorderResponse({}));
  }

  /**
   * @remarks
   * Description: 车险线索营销结果接收
   * Summary: 车险线索营销结果接收
   */
  async receiveLeadMarket(request: ReceiveLeadMarketRequest): Promise<ReceiveLeadMarketResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.receiveLeadMarketEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 车险线索营销结果接收
   * Summary: 车险线索营销结果接收
   */
  async receiveLeadMarketEx(request: ReceiveLeadMarketRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ReceiveLeadMarketResponse> {
    Util.validateModel(request);
    return $tea.cast<ReceiveLeadMarketResponse>(await this.doRequest("1.0", "antcloud.insurance.lead.market.receive", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ReceiveLeadMarketResponse({}));
  }

  /**
   * @remarks
   * Description: 营销投保短链获取
   * Summary: 营销投保短链获取
   */
  async getMarketingInsureurl(request: GetMarketingInsureurlRequest): Promise<GetMarketingInsureurlResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getMarketingInsureurlEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 营销投保短链获取
   * Summary: 营销投保短链获取
   */
  async getMarketingInsureurlEx(request: GetMarketingInsureurlRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetMarketingInsureurlResponse> {
    Util.validateModel(request);
    return $tea.cast<GetMarketingInsureurlResponse>(await this.doRequest("1.0", "antcloud.insurance.marketing.insureurl.get", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetMarketingInsureurlResponse({}));
  }

  /**
   * @remarks
   * Description: 营销保单出单信息事件回传
   * Summary: 营销保单出单信息事件回传
   */
  async callbackMarketingEvent(request: CallbackMarketingEventRequest): Promise<CallbackMarketingEventResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMarketingEventEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 营销保单出单信息事件回传
   * Summary: 营销保单出单信息事件回传
   */
  async callbackMarketingEventEx(request: CallbackMarketingEventRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMarketingEventResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMarketingEventResponse>(await this.doRequest("1.0", "antcloud.insurance.marketing.event.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMarketingEventResponse({}));
  }

  /**
   * @remarks
   * Description: 营销退保信息回传
   * Summary: 营销退保事件回传
   */
  async callbackMarketingPolicycancel(request: CallbackMarketingPolicycancelRequest): Promise<CallbackMarketingPolicycancelResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMarketingPolicycancelEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 营销退保信息回传
   * Summary: 营销退保事件回传
   */
  async callbackMarketingPolicycancelEx(request: CallbackMarketingPolicycancelRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMarketingPolicycancelResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMarketingPolicycancelResponse>(await this.doRequest("1.0", "antcloud.insurance.marketing.policycancel.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMarketingPolicycancelResponse({}));
  }

  /**
   * @remarks
   * Description: 车险线索查询
   * Summary: 车险线索查询
   */
  async queryLeadMarket(request: QueryLeadMarketRequest): Promise<QueryLeadMarketResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryLeadMarketEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 车险线索查询
   * Summary: 车险线索查询
   */
  async queryLeadMarketEx(request: QueryLeadMarketRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryLeadMarketResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryLeadMarketResponse>(await this.doRequest("1.0", "antcloud.insurance.lead.market.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryLeadMarketResponse({}));
  }

  /**
   * @remarks
   * Description: 理想车险事件通知
   * Summary: 理想车险事件通知
   */
  async notifyAutoinsuranceEvent(request: NotifyAutoinsuranceEventRequest): Promise<NotifyAutoinsuranceEventResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.notifyAutoinsuranceEventEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 理想车险事件通知
   * Summary: 理想车险事件通知
   */
  async notifyAutoinsuranceEventEx(request: NotifyAutoinsuranceEventRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<NotifyAutoinsuranceEventResponse> {
    Util.validateModel(request);
    return $tea.cast<NotifyAutoinsuranceEventResponse>(await this.doRequest("1.0", "antcloud.insurance.autoinsurance.event.notify", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new NotifyAutoinsuranceEventResponse({}));
  }

  /**
   * @remarks
   * Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
   * Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
   */
  async uploadMktFile(request: UploadMktFileRequest): Promise<UploadMktFileResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.uploadMktFileEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
   * Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
   */
  async uploadMktFileEx(request: UploadMktFileRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UploadMktFileResponse> {
    if (!Util.isUnset(request.fileObject)) {
      let uploadReq = new CreateAntcloudGatewayxFileUploadRequest({
        authToken: request.authToken,
        apiCode: "antcloud.insurance.mkt.file.upload",
        fileName: request.fileObjectName,
      });
      let uploadResp = await this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
      if (!AntchainUtil.isSuccess(uploadResp.resultCode, "ok")) {
        let uploadMktFileResponse = new UploadMktFileResponse({
          reqMsgId: uploadResp.reqMsgId,
          resultCode: uploadResp.resultCode,
          resultMsg: uploadResp.resultMsg,
        });
        return uploadMktFileResponse;
      }

      let uploadHeaders = AntchainUtil.parseUploadHeaders(uploadResp.uploadHeaders);
      await AntchainUtil.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
      request.fileId = uploadResp.fileId;
      request.fileObject = null;
    }

    Util.validateModel(request);
    return $tea.cast<UploadMktFileResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.file.upload", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UploadMktFileResponse({}));
  }

  /**
   * @remarks
   * Description: 保险营销效果回传
   * Summary: 保险营销效果回传
   */
  async callbackMktEffect(request: CallbackMktEffectRequest): Promise<CallbackMktEffectResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackMktEffectEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 保险营销效果回传
   * Summary: 保险营销效果回传
   */
  async callbackMktEffectEx(request: CallbackMktEffectRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackMktEffectResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackMktEffectResponse>(await this.doRequest("1.0", "antcloud.insurance.mkt.effect.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackMktEffectResponse({}));
  }

  /**
   * @remarks
   * Description: 商机数量推送接口
   * Summary: 商机数量接收
   */
  async receiveBusinessOpportunities(request: ReceiveBusinessOpportunitiesRequest): Promise<ReceiveBusinessOpportunitiesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.receiveBusinessOpportunitiesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 商机数量推送接口
   * Summary: 商机数量接收
   */
  async receiveBusinessOpportunitiesEx(request: ReceiveBusinessOpportunitiesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ReceiveBusinessOpportunitiesResponse> {
    Util.validateModel(request);
    return $tea.cast<ReceiveBusinessOpportunitiesResponse>(await this.doRequest("1.0", "antcloud.insurance.business.opportunities.receive", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ReceiveBusinessOpportunitiesResponse({}));
  }

  /**
   * @remarks
   * Description: 创建HTTP PUT提交的文件上传
   * Summary: 文件上传创建
   */
  async createAntcloudGatewayxFileUpload(request: CreateAntcloudGatewayxFileUploadRequest): Promise<CreateAntcloudGatewayxFileUploadResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createAntcloudGatewayxFileUploadEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 创建HTTP PUT提交的文件上传
   * Summary: 文件上传创建
   */
  async createAntcloudGatewayxFileUploadEx(request: CreateAntcloudGatewayxFileUploadRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateAntcloudGatewayxFileUploadResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateAntcloudGatewayxFileUploadResponse>(await this.doRequest("1.0", "antcloud.gatewayx.file.upload.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateAntcloudGatewayxFileUploadResponse({}));
  }

}
