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

// 版本范围边界定义
export class Bound extends $tea.Model {
  // 边界版本号；eKYT 范围匹配要求使用 x.y.z 数字版本格式。
  /**
   * @example
   * 1.0.0
   */
  versionNo?: string;
  // 是否包含该边界；true 表示闭区间，false 表示开区间。
  /**
   * @example
   * true
   */
  inclusive?: boolean;
  static names(): { [key: string]: string } {
    return {
      versionNo: 'version_no',
      inclusive: 'inclusive',
    };
  }

  static types(): { [key: string]: any } {
    return {
      versionNo: 'string',
      inclusive: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 结构化版本谓词
export class ContinuousOtaVersionPredicate extends $tea.Model {
  // 匹配类型：ANY、EXACT 或 RANGE；非 eKYT 模块仅支持 ANY 和 EXACT。
  /**
   * @example
   * ANY
   */
  type: string;
  // 精确匹配的版本号，仅在 type 为 EXACT 时使用。
  /**
   * @example
   * 1.0.0
   */
  exactVersionNo?: string;
  // 版本范围下界，仅在 type 为 RANGE 时使用。
  /**
   * @example
   * undefined
   */
  lower?: Bound;
  // 版本范围上界，仅在 type 为 RANGE 时使用。
  /**
   * @example
   * undefined
   */
  upper?: Bound;
  static names(): { [key: string]: string } {
    return {
      type: 'type',
      exactVersionNo: 'exact_version_no',
      lower: 'lower',
      upper: 'upper',
    };
  }

  static types(): { [key: string]: any } {
    return {
      type: 'string',
      exactVersionNo: 'string',
      lower: Bound,
      upper: Bound,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iot平台权限数据
export class IotBasicPermissionData extends $tea.Model {
  // 权限编码
  /**
   * @example
   * ADD_DEVICE
   */
  permissionCode: string;
  // 权限名称
  /**
   * @example
   * 注册设备
   */
  permissionName: string;
  // 权限内容
  /**
   * @example
   * 权限内容
   */
  permissionData: string;
  // 权限类型
  /**
   * @example
   * 权限类型
   */
  permissionType: string;
  // 权限模块
  /**
   * @example
   * 权限模块
   */
  module: string;
  static names(): { [key: string]: string } {
    return {
      permissionCode: 'permission_code',
      permissionName: 'permission_name',
      permissionData: 'permission_data',
      permissionType: 'permission_type',
      module: 'module',
    };
  }

  static types(): { [key: string]: any } {
    return {
      permissionCode: 'string',
      permissionName: 'string',
      permissionData: 'string',
      permissionType: 'string',
      module: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 连续推送规则响应
export class ContinuousOtaOpenApiRuleResponse extends $tea.Model {
  // 规则 ID
  /**
   * @example
   * 735103937447464960
   */
  ruleId?: string;
  // 规则在请求列表中的位置
  /**
   * @example
   * 规则在请求列表中的位置
   */
  requestIndex?: string;
  // 规则乐观锁版本号
  /**
   * @example
   * 规则乐观锁版本号
   */
  lockVersion?: string;
  // 触发连续推送规则的设备上报模块名
  /**
   * @example
   * BLE
   */
  triggerModuleName?: string;
  // 结构化版本谓词
  /**
   * @example
   * undefined
   */
  versionPredicate?: ContinuousOtaVersionPredicate;
  // 服务端规范化版本谓词后生成的摘要
  /**
   * @example
   * 服务端规范化版本谓词后生成的摘要
   */
  predicateHash?: string;
  // 规则命中后需要升级的目标固件 ID
  /**
   * @example
   * 规则命中后需要升级的目标固件 ID
   */
  firmwareId?: string;
  // 目标固件模块名
  /**
   * @example
   * 目标固件模块名
   */
  targetModuleName?: string;
  // 目标固件版本号
  /**
   * @example
   * 目标固件版本号
   */
  targetVersionNo?: string;
  // 目标设备选择类型
  /**
   * @example
   * 目标设备选择类型
   */
  targetSelection?: string;
  // 规则执行通道
  /**
   * @example
   * 规则执行通道
   */
  executionChannel?: string;
  // OTA 升级模式
  /**
   * @example
   * OTA 升级模式
   */
  upgradeMode?: string;
  // 是否主动推送升级
  /**
   * @example
   * 是否主动推送升级
   */
  needPush?: boolean;
  // 是否需要设备确认
  /**
   * @example
   * 是否需要设备确认
   */
  needConfirm?: boolean;
  // 失败重试次数
  /**
   * @example
   * 失败重试次数
   */
  retryCount?: string;
  // 重试间隔
  /**
   * @example
   * 重试间隔
   */
  retryInterval?: string;
  // 单次升级超时时间
  /**
   * @example
   * 单次升级超时时间
   */
  timeoutInMinutes?: string;
  // 规则命中后的延迟执行时间
  /**
   * @example
   * 规则命中后的延迟执行时间
   */
  delayInSeconds?: string;
  // 规则是否启用
  /**
   * @example
   * 规则是否启用
   */
  enabled?: boolean;
  // 规则设备范围
  /**
   * @example
   * 规则设备范围
   */
  deviceScopeType?: string;
  // 规则生命周期状态
  /**
   * @example
   * 规则生命周期状态
   */
  lifecycleStatus?: string;
  // 规则创建来源
  /**
   * @example
   * 规则创建来源
   */
  creationSource?: string;
  // 规则创建来源说明
  /**
   * @example
   * 规则创建来源说明
   */
  creationSourceDescription?: string;
  // 自动建批接口的幂等请求号
  /**
   * @example
   * 自动建批接口的幂等请求号
   */
  createRequestId?: string;
  static names(): { [key: string]: string } {
    return {
      ruleId: 'rule_id',
      requestIndex: 'request_index',
      lockVersion: 'lock_version',
      triggerModuleName: 'trigger_module_name',
      versionPredicate: 'version_predicate',
      predicateHash: 'predicate_hash',
      firmwareId: 'firmware_id',
      targetModuleName: 'target_module_name',
      targetVersionNo: 'target_version_no',
      targetSelection: 'target_selection',
      executionChannel: 'execution_channel',
      upgradeMode: 'upgrade_mode',
      needPush: 'need_push',
      needConfirm: 'need_confirm',
      retryCount: 'retry_count',
      retryInterval: 'retry_interval',
      timeoutInMinutes: 'timeout_in_minutes',
      delayInSeconds: 'delay_in_seconds',
      enabled: 'enabled',
      deviceScopeType: 'device_scope_type',
      lifecycleStatus: 'lifecycle_status',
      creationSource: 'creation_source',
      creationSourceDescription: 'creation_source_description',
      createRequestId: 'create_request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      ruleId: 'string',
      requestIndex: 'string',
      lockVersion: 'string',
      triggerModuleName: 'string',
      versionPredicate: ContinuousOtaVersionPredicate,
      predicateHash: 'string',
      firmwareId: 'string',
      targetModuleName: 'string',
      targetVersionNo: 'string',
      targetSelection: 'string',
      executionChannel: 'string',
      upgradeMode: 'string',
      needPush: 'boolean',
      needConfirm: 'boolean',
      retryCount: 'string',
      retryInterval: 'string',
      timeoutInMinutes: 'string',
      delayInSeconds: 'string',
      enabled: 'boolean',
      deviceScopeType: 'string',
      lifecycleStatus: 'string',
      creationSource: 'string',
      creationSourceDescription: 'string',
      createRequestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// Agent MCP 工具服务配置：含工具白名单与审批声明（R2 授权流，approval_* 三字段缺省走服务端 fail-closed 安全缺省）
export class McpInfo extends $tea.Model {
  // mcp名字
  /**
   * @example
   * undefined
   */
  name: string;
  // 协议类型：STREAM_HTTP / SSE / STDIO（大小写不敏感）
  /**
   * @example
   * STREAM_HTTP
   */
  transport: string;
  // 协议地址
  /**
   * @example
   * undefined
   */
  endpoint?: string;
  // 请求头键值对 JSON 字符串，可含鉴权密钥
  /**
   * @example
   * undefined
   */
  headers?: string;
  // mcp 幂等标识（agent.detail 回传值，编辑复用）
  /**
   * @example
   * undefined
   */
  mcpId: string;
  // 工具名白名单：只列出的工具暴露给 LLM，至少 1 个
  /**
   * @example
   * undefined
   */
  tools?: string[];
  // 该 MCP 的工具默认是否需要用户审批确认（R2 授权流）；缺省按服务端安全缺省 true
  /**
   * @example
   * undefined
   */
  approvalRequired?: boolean;
  // 免审批工具名名单：无需用户确认直接执行；缺省空（全部按 approval_required 判定）
  /**
   * @example
   * undefined
   */
  approvalExemptTools?: string[];
  // 审批交互开关：true 时需审批工具经 INTERACTION_REQUIRED→DECIDE 用户确认；false 时需审批工具不派发（fail-closed）
  /**
   * @example
   * undefined
   */
  approvalEnabled?: boolean;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      transport: 'transport',
      endpoint: 'endpoint',
      headers: 'headers',
      mcpId: 'mcp_id',
      tools: 'tools',
      approvalRequired: 'approval_required',
      approvalExemptTools: 'approval_exempt_tools',
      approvalEnabled: 'approval_enabled',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      transport: 'string',
      endpoint: 'string',
      headers: 'string',
      mcpId: 'string',
      tools: { 'type': 'array', 'itemType': 'string' },
      approvalRequired: 'boolean',
      approvalExemptTools: { 'type': 'array', 'itemType': 'string' },
      approvalEnabled: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 资源定位信息
export class BaiResourceLocation extends $tea.Model {
  // 资源定位类型
  // HTTP_URL：资源url
  // STRING_BASE64：资源base64字符串（不带base64头部）
  /**
   * @example
   * HTTP_URL, STRING_BASE64
   */
  locationType: string;
  // 资源定位值
  /**
   * @example
   * abc
   */
  locationValue: string;
  static names(): { [key: string]: string } {
    return {
      locationType: 'location_type',
      locationValue: 'location_value',
    };
  }

  static types(): { [key: string]: any } {
    return {
      locationType: 'string',
      locationValue: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 语音参数（I-0133）
export class OpenApiVoiceParameters extends $tea.Model {
  // 未确证规范映射/默认为null，不把SDK rate默认当规范已生效
  /**
   * @example
   * undefined
   */
  speed: number;
  // 未确证为null；SDK pitchRate默认1不等于半音0
  /**
   * @example
   * undefined
   */
  pitch: number;
  // Cosyvoice原应用默认100；其他未确证默认null
  /**
   * @example
   * undefined
   */
  volume: number;
  static names(): { [key: string]: string } {
    return {
      speed: 'speed',
      pitch: 'pitch',
      volume: 'volume',
    };
  }

  static types(): { [key: string]: any } {
    return {
      speed: 'number',
      pitch: 'number',
      volume: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// skill信息
export class SkillInfo extends $tea.Model {
  // skill名称
  /**
   * @example
   * xxx
   */
  name: string;
  // 版本
  /**
   * @example
   * 1.2
   */
  version: string;
  // oss地址
  /**
   * @example
   * url
   */
  url: string;
  // skillId
  /**
   * @example
   * 11223344556778899
   */
  skillId: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      version: 'version',
      url: 'url',
      skillId: 'skill_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      version: 'string',
      url: 'string',
      skillId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// Turn 级 token 汇总（首段与所有续接之和）；推理/缓存分项仅在可确认时返回
export class TurnUsageTotal extends $tea.Model {
  // 输入 token 合计
  /**
   * @example
   * undefined
   */
  inputTokens: number;
  // 输出 token 合计
  /**
   * @example
   * undefined
   */
  outputTokens: number;
  // token 总量合计
  /**
   * @example
   * undefined
   */
  totalTokens: number;
  // 推理 token；口径未知时不返回，不代表 0
  /**
   * @example
   * undefined
   */
  reasoningTokens?: number;
  // 缓存命中 token；口径未知时不返回
  /**
   * @example
   * undefined
   */
  cachedReadTokens?: number;
  // 缓存写入 token；口径未知时不返回
  /**
   * @example
   * undefined
   */
  cachedWriteTokens?: number;
  static names(): { [key: string]: string } {
    return {
      inputTokens: 'input_tokens',
      outputTokens: 'output_tokens',
      totalTokens: 'total_tokens',
      reasoningTokens: 'reasoning_tokens',
      cachedReadTokens: 'cached_read_tokens',
      cachedWriteTokens: 'cached_write_tokens',
    };
  }

  static types(): { [key: string]: any } {
    return {
      inputTokens: 'number',
      outputTokens: 'number',
      totalTokens: 'number',
      reasoningTokens: 'number',
      cachedReadTokens: 'number',
      cachedWriteTokens: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// sdk信息
export class SdkModel extends $tea.Model {
  // 主键id
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtCreate: string;
  // 修改时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtModified: string;
  // 设备SDK公钥
  /**
   * @example
   * MEUCIDxNwV7tXGlZ9VW19p...
   */
  verifyKey: string;
  // SDK版本号
  /**
   * @example
   * mqV1.0
   */
  sdkVersionStr?: string;
  // sdk模型
  /**
   * @example
   * {"version":"1.0.0"}
   */
  metaModel?: string;
  // 平台
  /**
   * @example
   * windows
   */
  platform?: string;
  // 公司名称
  /**
   * @example
   * alipay
   */
  corpName?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      verifyKey: 'verify_key',
      sdkVersionStr: 'sdk_version_str',
      metaModel: 'meta_model',
      platform: 'platform',
      corpName: 'corp_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      verifyKey: 'string',
      sdkVersionStr: 'string',
      metaModel: 'string',
      platform: 'string',
      corpName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// ProductKey信息
export class ProductKeyModel extends $tea.Model {
  // 主键id
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtCreate: string;
  // 更新时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtModified: string;
  // 设备端ProductKey
  /**
   * @example
   * DEV-0101
   */
  productKey: string;
  // 场景码
  /**
   * @example
   * testScene
   */
  scene: string;
  // 租户Id 
  /**
   * @example
   * testTenant
   */
  tenantName: string;
  // 数据模型id 
  /**
   * @example
   * model_001
   */
  dataModelId: string;
  // sdk前缀
  /**
   * @example
   * sdk_
   */
  sdkVersionPrefix: string;
  // 制造商
  /**
   * @example
   * alibaba
   */
  manufacturer?: string;
  // 顾客
  /**
   * @example
   * alipay
   */
  customer?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      productKey: 'product_key',
      scene: 'scene',
      tenantName: 'tenant_name',
      dataModelId: 'data_model_id',
      sdkVersionPrefix: 'sdk_version_prefix',
      manufacturer: 'manufacturer',
      customer: 'customer',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      productKey: 'string',
      scene: 'string',
      tenantName: 'string',
      dataModelId: 'string',
      sdkVersionPrefix: 'string',
      manufacturer: 'string',
      customer: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 场景码信息
export class SceneModel extends $tea.Model {
  // 主键id
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtCreate: string;
  // 修改时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtModified: string;
  // 场景名
  /**
   * @example
   * testScene
   */
  sceneName: string;
  // 是否托管
  /**
   * @example
   * ESCROWED
   */
  escrowed?: string;
  // 私钥密码
  /**
   * @example
   * MEUCI..
   */
  privateKeyPassword?: string;
  // 租户
  /**
   * @example
   * testTenant
   */
  tenantName?: string;
  // 场景类型
  /**
   * @example
   * 共享单车
   */
  sceneType?: string;
  // 是否跳过中台数据校验处理
  /**
   * @example
   * true, false
   */
  skipPegasus?: boolean;
  // 定制数据处理类 , 使用用逗号分隔
  /**
   * @example
   * XXX_GPS_PROCESSOR
   */
  customerProcessor?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      sceneName: 'scene_name',
      escrowed: 'escrowed',
      privateKeyPassword: 'private_key_password',
      tenantName: 'tenant_name',
      sceneType: 'scene_type',
      skipPegasus: 'skip_pegasus',
      customerProcessor: 'customer_processor',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      sceneName: 'string',
      escrowed: 'string',
      privateKeyPassword: 'string',
      tenantName: 'string',
      sceneType: 'string',
      skipPegasus: 'boolean',
      customerProcessor: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 数据校验失败返回体
export class DataVerifyFailureData extends $tea.Model {
  // 主键id 
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtCreate: string;
  // Alipay-0101
  /**
   * @example
   * 场景码
   */
  scene: string;
  // 设备ID 
  /**
   * @example
   * device_id_001
   */
  deviceId?: string;
  // 发行设备ID 
  /**
   * @example
   * 00202009111700539276
   */
  disDeviceId?: string;
  // 类型：0:数据上报;1:数据完整性校验
  /**
   * @example
   * 0
   */
  type: number;
  // c89b65a2e3afd604977c0....
  /**
   * @example
   * 公钥
   */
  publicKey?: string;
  // 验签类型：0(RAW_DATA)；1(公钥格式为PEM)；2(公钥格式为DER)
  /**
   * @example
   * 0
   */
  formatType?: number;
  // 验证内容hash
  /**
   * @example
   * aa5304221185b370ea84d...
   */
  contentId?: string;
  // 验证内容
  /**
   * @example
   * {"content":"demo",...}
   */
  content?: string;
  // 签名
  /**
   * @example
   * 9b47e12b0ddb8df...
   */
  signature?: string;
  // 错误信息
  /**
   * @example
   * 数据验真失败
   */
  failMessage?: string;
  // 补充数据
  /**
   * @example
   * {“DEVICE-ID”:"DEMO-001"}
   */
  extraData?: string;
  // 数据来源：0(普通数据上报)；1(MAAS数据上报)；2(设备业务数据上报);3(标签流转)
  /**
   * @example
   * 0
   */
  source?: number;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      scene: 'scene',
      deviceId: 'device_id',
      disDeviceId: 'dis_device_id',
      type: 'type',
      publicKey: 'public_key',
      formatType: 'format_type',
      contentId: 'content_id',
      content: 'content',
      signature: 'signature',
      failMessage: 'fail_message',
      extraData: 'extra_data',
      source: 'source',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      scene: 'string',
      deviceId: 'string',
      disDeviceId: 'string',
      type: 'number',
      publicKey: 'string',
      formatType: 'number',
      contentId: 'string',
      content: 'string',
      signature: 'string',
      failMessage: 'string',
      extraData: 'string',
      source: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotx时间
export class TripDuration extends $tea.Model {
  // 时间
  /**
   * @example
   * "1.2"
   */
  value: string;
  // 时间单位
  /**
   * @example
   * "h"
   */
  unit: string;
  static names(): { [key: string]: string } {
    return {
      value: 'value',
      unit: 'unit',
    };
  }

  static types(): { [key: string]: any } {
    return {
      value: 'string',
      unit: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 字典对象
export class DictionaryInfoBO extends $tea.Model {
  // 字典key
  /**
   * @example
   * key1
   */
  label: string;
  // 字典value
  /**
   * @example
   * a
   */
  value: string;
  static names(): { [key: string]: string } {
    return {
      label: 'label',
      value: 'value',
    };
  }

  static types(): { [key: string]: any } {
    return {
      label: 'string',
      value: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租户信息
export class PermissionedTenantModel extends $tea.Model {
  // 主键Id
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  gmtCreate: string;
  // 修改时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  gmtModified: string;
  // 租户名称
  /**
   * @example
   * testTenant
   */
  tenantName: string;
  // 公司名称
  /**
   * @example
   * alipay
   */
  orgName: string;
  // 租户所有人标识
  /**
   * @example
   * alipay
   */
  owner?: string;
  // 网关私钥
  /**
   * @example
   * MEUCIDxNw...
   */
  gatewayPrivateKey?: string;
  // 网关公钥
  /**
   * @example
   * MEUCID...
   */
  gatewayPublicKey?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      tenantName: 'tenant_name',
      orgName: 'org_name',
      owner: 'owner',
      gatewayPrivateKey: 'gateway_private_key',
      gatewayPublicKey: 'gateway_public_key',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      tenantName: 'string',
      orgName: 'string',
      owner: 'string',
      gatewayPrivateKey: 'string',
      gatewayPublicKey: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品模板信息（I-0133）
export class OpenApiTemplateInfo extends $tea.Model {
  /**
   * @example
   * undefined
   */
  language: string;
  /**
   * @example
   * id_example
   */
  voiceId: string;
  /**
   * @example
   * 示例说明
   */
  rolePrompt: string;
  /**
   * @example
   * id_example
   */
  modelId: string;
  /**
   * @example
   * undefined
   */
  voiceParameters: OpenApiVoiceParameters;
  /**
   * @example
   * id_example
   */
  templateId: string;
  /**
   * @example
   * 测试产品
   */
  name: string;
  /**
   * @example
   * undefined
   */
  defaultTemplate: boolean;
  /**
   * @example
   * undefined
   */
  baseTemplateId?: string;
  static names(): { [key: string]: string } {
    return {
      language: 'language',
      voiceId: 'voice_id',
      rolePrompt: 'role_prompt',
      modelId: 'model_id',
      voiceParameters: 'voice_parameters',
      templateId: 'template_id',
      name: 'name',
      defaultTemplate: 'default_template',
      baseTemplateId: 'base_template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      language: 'string',
      voiceId: 'string',
      rolePrompt: 'string',
      modelId: 'string',
      voiceParameters: OpenApiVoiceParameters,
      templateId: 'string',
      name: 'string',
      defaultTemplate: 'boolean',
      baseTemplateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品数字指纹子鉴定项鉴定结果
export class GoodsDigitalFingerprintPointIdentificationResult extends $tea.Model {
  // 子鉴定项
  /**
   * @example
   * 子鉴定项
   */
  subPointName: string;
  // 商品数字指纹鉴定子项鉴定结果
  /**
   * @example
   * REAL
   */
  result: string;
  // 鉴定子项鉴定得分
  /**
   * @example
   * 0.92
   */
  grade: string;
  static names(): { [key: string]: string } {
    return {
      subPointName: 'sub_point_name',
      result: 'result',
      grade: 'grade',
    };
  }

  static types(): { [key: string]: any } {
    return {
      subPointName: 'string',
      result: 'string',
      grade: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备采购订单元素
export class IotBasicDeviceOrderItem extends $tea.Model {
  // 蚂蚁链IoT平台设备唯一ID
  /**
   * @example
   * 12321321
   */
  deviceDid: string;
  // 设备唯一编号
  /**
   * @example
   * 12321321
   */
  deviceSn: string;
  // 设备金额，精确到小数后两位
  /**
   * @example
   * 234.01
   */
  paymentAmount: string;
  static names(): { [key: string]: string } {
    return {
      deviceDid: 'device_did',
      deviceSn: 'device_sn',
      paymentAmount: 'payment_amount',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceDid: 'string',
      deviceSn: 'string',
      paymentAmount: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品级 OTA 连续推送策略响应
export class ContinuousOtaOpenApiPolicyResponse extends $tea.Model {
  // 租户id
  /**
   * @example
   * 租户id
   */
  tenantId?: string;
  // 策略所属产品可信标识
  /**
   * @example
   * A7njznJkBrCCDdeIKl
   */
  trustProductKey?: string;
  // 产品策略主键
  /**
   * @example
   * 734794542196985856
   */
  policyId?: string;
  // 产品下规则集合版本
  /**
   * @example
   * 产品下规则集合版本
   */
  rulesVersion?: string;
  // 产品全局白名单版本
  /**
   * @example
   * 产品全局白名单版本
   */
  whitelistVersion?: string;
  // 当前有效白名单成员数量
  /**
   * @example
   * 当前有效白名单成员数量
   */
  whitelistCount?: string;
  // 当前产品配置是否允许整体删除
  /**
   * @example
   * false
   */
  deletable?: boolean;
  // 当前产品配置不可删除的稳定原因编码列表
  /**
   * @example
   * undefined
   */
  deleteBlockedReasons?: string[];
  // 产品当前生效的连续推送规则列表
  /**
   * @example
   * undefined
   */
  rules?: ContinuousOtaOpenApiRuleResponse[];
  static names(): { [key: string]: string } {
    return {
      tenantId: 'tenant_id',
      trustProductKey: 'trust_product_key',
      policyId: 'policy_id',
      rulesVersion: 'rules_version',
      whitelistVersion: 'whitelist_version',
      whitelistCount: 'whitelist_count',
      deletable: 'deletable',
      deleteBlockedReasons: 'delete_blocked_reasons',
      rules: 'rules',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenantId: 'string',
      trustProductKey: 'string',
      policyId: 'string',
      rulesVersion: 'string',
      whitelistVersion: 'string',
      whitelistCount: 'string',
      deletable: 'boolean',
      deleteBlockedReasons: { 'type': 'array', 'itemType': 'string' },
      rules: { 'type': 'array', 'itemType': ContinuousOtaOpenApiRuleResponse },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iot平台角色信息
export class IotBasicRolePermission extends $tea.Model {
  // 角色编码
  /**
   * @example
   * 角色编码
   */
  roleCode: string;
  // 角色名称
  /**
   * @example
   * 角色名称
   */
  roleName: string;
  // 权限列表
  /**
   * @example
   * 权限列表
   */
  permissionList: IotBasicPermissionData[];
  static names(): { [key: string]: string } {
    return {
      roleCode: 'role_code',
      roleName: 'role_name',
      permissionList: 'permission_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      roleCode: 'string',
      roleName: 'string',
      permissionList: { 'type': 'array', 'itemType': IotBasicPermissionData },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 管理面连续推送规则响应
export class ContinuousOtaRuleResponse extends $tea.Model {
  // 规则 ID
  /**
   * @example
   * 649425581309837312
   */
  ruleId?: string;
  // 规则在请求列表中的位置；非请求校验响应时为空
  /**
   * @example
   * 1
   */
  requestIndex?: number;
  // 规则乐观锁版本号，以字符串返回
  /**
   * @example
   * 1
   */
  lockVersion?: string;
  // 触发连续推送规则的设备上报模块名
  /**
   * @example
   * BLE
   */
  triggerModuleName?: string;
  // 触发版本匹配条件
  /**
   * @example
   * undefined
   */
  versionPredicate?: ContinuousOtaVersionPredicate;
  // 服务端规范化版本谓词后生成的摘要
  /**
   * @example
   * ee76b371d0352fc0fbb17a19fdf584b2352eb8948583a620ce8ba3b238956c3c
   */
  predicateHash?: string;
  // 规则命中后需要升级的目标固件 ID
  /**
   * @example
   * 84a1f449422946d2a4e87c1c23503f6b
   */
  firmwareId?: string;
  // 目标固件模块名
  /**
   * @example
   * ble
   */
  targetModuleName?: string;
  // 目标固件版本号
  /**
   * @example
   * 1.0.0
   */
  targetVersionNo?: string;
  // 目标设备选择类型，管理面固定为 SPECIFIC
  /**
   * @example
   * SPECIFIC
   */
  targetSelection?: string;
  // 规则执行通道
  /**
   * @example
   * TUYA_4G
   */
  executionChannel?: string;
  // OTA 升级模式
  /**
   * @example
   * SILENT
   */
  upgradeMode?: string;
  // 是否主动推送升级
  /**
   * @example
   * true
   */
  needPush?: boolean;
  // 是否需要设备确认
  /**
   * @example
   * true
   */
  needConfirm?: boolean;
  // 失败重试次数
  /**
   * @example
   * 5
   */
  retryCount?: number;
  // 重试间隔，单位为分钟
  /**
   * @example
   * 5
   */
  retryInterval?: number;
  // 单次升级超时时间，单位为分钟
  /**
   * @example
   * 1
   */
  timeoutInMinutes?: number;
  // 规则命中后的延迟执行时间，单位为秒
  /**
   * @example
   * 1
   */
  delayInSeconds?: number;
  // 规则是否启用
  /**
   * @example
   * true
   */
  enabled?: boolean;
  // 规则设备范围
  /**
   * @example
   * ALL_DEVICES
   */
  deviceScopeType?: string;
  // 规则生命周期状态
  /**
   * @example
   * READY
   */
  lifecycleStatus?: string;
  // 规则创建来源：MANUAL_CONFIG 或 MODULE_VERSION_JOB。
  /**
   * @example
   * MANUAL_CONFIG
   */
  creationSource?: string;
  // 规则创建来源说明
  /**
   * @example
   * 由连续推送规则配置接口创建
   */
  creationSourceDescription?: string;
  // 自动建批接口的幂等请求号
  /**
   * @example
   * 自动建批接口的幂等请求号
   */
  createRequestId?: string;
  static names(): { [key: string]: string } {
    return {
      ruleId: 'rule_id',
      requestIndex: 'request_index',
      lockVersion: 'lock_version',
      triggerModuleName: 'trigger_module_name',
      versionPredicate: 'version_predicate',
      predicateHash: 'predicate_hash',
      firmwareId: 'firmware_id',
      targetModuleName: 'target_module_name',
      targetVersionNo: 'target_version_no',
      targetSelection: 'target_selection',
      executionChannel: 'execution_channel',
      upgradeMode: 'upgrade_mode',
      needPush: 'need_push',
      needConfirm: 'need_confirm',
      retryCount: 'retry_count',
      retryInterval: 'retry_interval',
      timeoutInMinutes: 'timeout_in_minutes',
      delayInSeconds: 'delay_in_seconds',
      enabled: 'enabled',
      deviceScopeType: 'device_scope_type',
      lifecycleStatus: 'lifecycle_status',
      creationSource: 'creation_source',
      creationSourceDescription: 'creation_source_description',
      createRequestId: 'create_request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      ruleId: 'string',
      requestIndex: 'number',
      lockVersion: 'string',
      triggerModuleName: 'string',
      versionPredicate: ContinuousOtaVersionPredicate,
      predicateHash: 'string',
      firmwareId: 'string',
      targetModuleName: 'string',
      targetVersionNo: 'string',
      targetSelection: 'string',
      executionChannel: 'string',
      upgradeMode: 'string',
      needPush: 'boolean',
      needConfirm: 'boolean',
      retryCount: 'number',
      retryInterval: 'number',
      timeoutInMinutes: 'number',
      delayInSeconds: 'number',
      enabled: 'boolean',
      deviceScopeType: 'string',
      lifecycleStatus: 'string',
      creationSource: 'string',
      creationSourceDescription: 'string',
      createRequestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// GoodsIdAndCount
export class GoodsIdAndCount extends $tea.Model {
  // 商品id
  /**
   * @example
   * 23123131
   */
  goodsSkuId: number;
  // 商品采购数量
  /**
   * @example
   * 100
   */
  count: number;
  static names(): { [key: string]: string } {
    return {
      goodsSkuId: 'goods_sku_id',
      count: 'count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      goodsSkuId: 'number',
      count: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 上下文占用分项明细（按 系统提示词/Skills/工具定义/对话 四类拆分，估算值，加总约等于 estimated_input_tokens）
export class ContextBreakdown extends $tea.Model {
  // 系统提示词占用token数（估算）
  /**
   * @example
   * undefined
   */
  systemPrompt?: number;
  // Skill/插件提示词占用token数（估算）
  /**
   * @example
   * undefined
   */
  skills?: number;
  // 工具定义占用token数（估算）
  /**
   * @example
   * undefined
   */
  toolDefinitions?: number;
  // 对话历史占用token数（估算）
  /**
   * @example
   * undefined
   */
  conversation?: number;
  static names(): { [key: string]: string } {
    return {
      systemPrompt: 'system_prompt',
      skills: 'skills',
      toolDefinitions: 'tool_definitions',
      conversation: 'conversation',
    };
  }

  static types(): { [key: string]: any } {
    return {
      systemPrompt: 'number',
      skills: 'number',
      toolDefinitions: 'number',
      conversation: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 查询业务数据交易结果对象数据
export class QueryChainDataTransactionResultData extends $tea.Model {
  // 所属业务
  /**
   * @example
   * SMART_CAR_KEY
   */
  bizScene: string;
  // 数据资产类型
  /**
   * @example
   * 123
   */
  dataScene: string;
  // 资产ID
  /**
   * @example
   * 123
   */
  assetId: string;
  // 租户id
  /**
   * @example
   * ASDFGHJK
   */
  tenantId: string;
  // 业务数据hash
  /**
   * @example
   * 123
   */
  textHash: string;
  // 时间
  timestamp?: number;
  static names(): { [key: string]: string } {
    return {
      bizScene: 'biz_scene',
      dataScene: 'data_scene',
      assetId: 'asset_id',
      tenantId: 'tenant_id',
      textHash: 'text_hash',
      timestamp: 'timestamp',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizScene: 'string',
      dataScene: 'string',
      assetId: 'string',
      tenantId: 'string',
      textHash: 'string',
      timestamp: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品单点鉴定结果
export class BaiGoodsPointIdentificationResult extends $tea.Model {
  // 鉴定点大项名称
  /**
   * @example
   * 内包装
   */
  pointName: string;
  // 鉴定点子项名称
  /**
   * @example
   * 顶部
   */
  subPointName: string;
  // 单点鉴定结果
  // REAL：鉴定为真
  // FAKE：鉴定为假
  // UNABLE_IDENTIFY：无法鉴定
  /**
   * @example
   * REAL
   */
  result: string;
  // 鉴定分数
  /**
   * @example
   * 0.92
   */
  grade?: string;
  // 用户侧的鉴定点point_id，直接将用户传入的user_point_id返回
  /**
   * @example
   * 100
   */
  userPointId?: string;
  // 鉴定评价
  /**
   * @example
   * 完全同一，趋于同一，不同一
   */
  appraiseMessage?: string;
  // 鉴定点图片资源定位符
  resourceLocation?: BaiResourceLocation;
  static names(): { [key: string]: string } {
    return {
      pointName: 'point_name',
      subPointName: 'sub_point_name',
      result: 'result',
      grade: 'grade',
      userPointId: 'user_point_id',
      appraiseMessage: 'appraise_message',
      resourceLocation: 'resource_location',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pointName: 'string',
      subPointName: 'string',
      result: 'string',
      grade: 'string',
      userPointId: 'string',
      appraiseMessage: 'string',
      resourceLocation: BaiResourceLocation,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二轮车操作日志
export class EBikeOperationLog extends $tea.Model {
  // 日志时间
  /**
   * @example
   * 2018-10-10 10:10
   */
  time: string;
  // 租户
  /**
   * @example
   * XXXXX
   */
  tenant: string;
  // 小程序应用Id
  /**
   * @example
   * 7006071575519
   */
  appId: string;
  // 用户id
  /**
   * @example
   * 700607
   */
  userId: string;
  // 设备id
  /**
   * @example
   * DEVICE700607157
   */
  deviceId?: string;
  // 操作时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  operateTime: string;
  // 操作描述
  /**
   * @example
   * 开锁成功
   */
  operateDesc: string;
  // 操作是否成功
  /**
   * @example
   * true, false
   */
  success: boolean;
  // 日志等级(info、warn、error)
  /**
   * @example
   * info
   */
  level?: string;
  static names(): { [key: string]: string } {
    return {
      time: 'time',
      tenant: 'tenant',
      appId: 'app_id',
      userId: 'user_id',
      deviceId: 'device_id',
      operateTime: 'operate_time',
      operateDesc: 'operate_desc',
      success: 'success',
      level: 'level',
    };
  }

  static types(): { [key: string]: any } {
    return {
      time: 'string',
      tenant: 'string',
      appId: 'string',
      userId: 'string',
      deviceId: 'string',
      operateTime: 'string',
      operateDesc: 'string',
      success: 'boolean',
      level: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 插件信息（I-0133）
export class OpenApiPluginInfo extends $tea.Model {
  /**
   * @example
   * id_example
   */
  pluginId: string;
  // 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
  /**
   * @example
   * undefined
   */
  type: string;
  // 枚举:OFFICIAL,CUSTOM
  /**
   * @example
   * undefined
   */
  provider: string;
  /**
   * @example
   * 测试产品
   */
  name: string;
  /**
   * @example
   * 示例说明
   */
  purpose: string;
  // 插件公开参数JSON Schema，不含Header值；JSON对象字符串
  /**
   * @example
   * undefined
   */
  parameterDefinitions?: string;
  static names(): { [key: string]: string } {
    return {
      pluginId: 'plugin_id',
      type: 'type',
      provider: 'provider',
      name: 'name',
      purpose: 'purpose',
      parameterDefinitions: 'parameter_definitions',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pluginId: 'string',
      type: 'string',
      provider: 'string',
      name: 'string',
      purpose: 'string',
      parameterDefinitions: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品数字指纹鉴定点
export class GoodsDigitalFingerprintPoint extends $tea.Model {
  // 鉴定点子项
  /**
   * @example
   * 正面
   */
  subPointName: string;
  // 微观图片url
  /**
   * @example
   * http://1001
   */
  microImageUrl: string;
  // 宏观图片url
  /**
   * @example
   * http://xxxx1002
   */
  macroImageUrl: string;
  static names(): { [key: string]: string } {
    return {
      subPointName: 'sub_point_name',
      microImageUrl: 'micro_image_url',
      macroImageUrl: 'macro_image_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      subPointName: 'string',
      microImageUrl: 'string',
      macroImageUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 告警策略
export class AlertStrategy extends $tea.Model {
  // 主键ID 
  /**
   * @example
   * 1
   */
  id: number;
  // 创建时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtCreate: string;
  // 更新时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtModified: string;
  // 租户
  /**
   * @example
   * alipay
   */
  tenantName: string;
  // 场景码
  // 
  /**
   * @example
   * alipay-0101
   */
  scene?: string;
  // 策略类型：DEBUG（技术联调）；MONITOR（生产监控）
  /**
   * @example
   * MONITOR
   */
  strategyType: string;
  // 策略详情，json格式
  /**
   * @example
   * [{  "alert_method": "DING_TALK",   "addresses": "",  "alert_strategy": "",   "params": {     "fail_days" : 10   } }, {  "alert_method": "EMAIL",   "addresses": "",  "alert_strategy": "",  "params": {       } }]
   */
  strategyDetail: string;
  // 是否启用，默认false
  /**
   * @example
   * true, false
   */
  enabled: boolean;
  // 备注
  /**
   * @example
   * 这是一条测试数据
   */
  remark?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      tenantName: 'tenant_name',
      scene: 'scene',
      strategyType: 'strategy_type',
      strategyDetail: 'strategy_detail',
      enabled: 'enabled',
      remark: 'remark',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      tenantName: 'string',
      scene: 'string',
      strategyType: 'string',
      strategyDetail: 'string',
      enabled: 'boolean',
      remark: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 子智能体详情
export class SubAgentInfo extends $tea.Model {
  // 智能体ID
  /**
   * @example
   * 智能体ID
   */
  agentId: string;
  // 智能体名称
  /**
   * @example
   * 碳矩阵智能体
   */
  agentName: string;
  // 模型提供方
  /**
   * @example
   * aliyun
   */
  modelProvider: string;
  // 模型
  /**
   * @example
   * qwen-plus
   */
  modelId: string;
  // skill信息
  /**
   * @example
   * undefined
   */
  skills: SkillInfo[];
  // mcp功能
  /**
   * @example
   * undefined
   */
  mcps: McpInfo[];
  // 实例id
  /**
   * @example
   * 实例id
   */
  instanceId: string;
  static names(): { [key: string]: string } {
    return {
      agentId: 'agent_id',
      agentName: 'agent_name',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      skills: 'skills',
      mcps: 'mcps',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      agentId: 'string',
      agentName: 'string',
      modelProvider: 'string',
      modelId: 'string',
      skills: { 'type': 'array', 'itemType': SkillInfo },
      mcps: { 'type': 'array', 'itemType': McpInfo },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 轮次模型调用用量
export class TurnModelCallsUsages extends $tea.Model {
  // 模型名
  /**
   * @example
   * undefined
   */
  model?: string;
  // 调用状态
  /**
   * @example
   * undefined
   */
  status?: string;
  // 输入token
  /**
   * @example
   * undefined
   */
  inputTokens?: number;
  // 输出token
  /**
   * @example
   * undefined
   */
  outputTokens?: number;
  // 总token
  /**
   * @example
   * undefined
   */
  totalTokens?: number;
  // 推理token
  /**
   * @example
   * undefined
   */
  reasoningTokens?: number;
  // 缓存读取token
  /**
   * @example
   * undefined
   */
  cachedReadTokens?: number;
  // 缓存写入token
  /**
   * @example
   * undefined
   */
  cachedWriteTokens?: number;
  // 单次模型调用耗时(毫秒)
  /**
   * @example
   * undefined
   */
  modelDurationMs?: number;
  // 轮次ID
  /**
   * @example
   * undefined
   */
  turnId?: string;
  // 该轮用量是否完整计量
  /**
   * @example
   * undefined
   */
  complete?: boolean;
  // 轮次总耗时(毫秒，含模型调用+工具执行)
  /**
   * @example
   * undefined
   */
  turnDurationMs?: number;
  static names(): { [key: string]: string } {
    return {
      model: 'model',
      status: 'status',
      inputTokens: 'input_tokens',
      outputTokens: 'output_tokens',
      totalTokens: 'total_tokens',
      reasoningTokens: 'reasoning_tokens',
      cachedReadTokens: 'cached_read_tokens',
      cachedWriteTokens: 'cached_write_tokens',
      modelDurationMs: 'model_duration_ms',
      turnId: 'turn_id',
      complete: 'complete',
      turnDurationMs: 'turn_duration_ms',
    };
  }

  static types(): { [key: string]: any } {
    return {
      model: 'string',
      status: 'string',
      inputTokens: 'number',
      outputTokens: 'number',
      totalTokens: 'number',
      reasoningTokens: 'number',
      cachedReadTokens: 'number',
      cachedWriteTokens: 'number',
      modelDurationMs: 'number',
      turnId: 'string',
      complete: 'boolean',
      turnDurationMs: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品的鉴定点图片信息
export class BaiGoodsPoint extends $tea.Model {
  // 鉴定点名称
  /**
   * @example
   * 内包装
   */
  pointName: string;
  // 鉴定点子项
  /**
   * @example
   * 正面
   */
  subPointName: string;
  // 鉴定点图片的url
  /**
   * @example
   * https://xxxxxx/a.png
   */
  imageUrl?: string;
  // 图片内容base64编码的字符串，该字段与image_url至少一个非空，同时传入以image_url为准
  /**
   * @example
   * /9j/4QyXRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEa......
   */
  imageBase64?: string;
  // 用户侧鉴定单关联id
  /**
   * @example
   * 100
   */
  userPointId?: string;
  static names(): { [key: string]: string } {
    return {
      pointName: 'point_name',
      subPointName: 'sub_point_name',
      imageUrl: 'image_url',
      imageBase64: 'image_base64',
      userPointId: 'user_point_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pointName: 'string',
      subPointName: 'string',
      imageUrl: 'string',
      imageBase64: 'string',
      userPointId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 对外设备展示标识
export class DeviceIdentity extends $tea.Model {
  // EKYT 全局唯一设备 ID
  /**
   * @example
   * FF9999995FF1020260610262F9D641B9
   */
  tuid?: string;
  // 可信唯一产品标识
  /**
   * @example
   * 5C7ku13XSCK1a7AKzR
   */
  trustProductKey?: string;
  // 可信唯一设备标识
  /**
   * @example
   * device_7480821483460534272
   */
  trustDeviceId?: string;
  // 设备名称
  /**
   * @example
   * 02:27:06:a6:10:ae
   */
  deviceName?: string;
  static names(): { [key: string]: string } {
    return {
      tuid: 'tuid',
      trustProductKey: 'trust_product_key',
      trustDeviceId: 'trust_device_id',
      deviceName: 'device_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tuid: 'string',
      trustProductKey: 'string',
      trustDeviceId: 'string',
      deviceName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 原始数据包
export class RawData extends $tea.Model {
  // 链上设备id
  /**
   * @example
   * 1122
   */
  chainDeviceId?: string;
  // 数据内容
  /**
   * @example
   * {"a","11"}
   */
  content: string;
  // 设备id
  /**
   * @example
   * 433
   */
  deviceId?: string;
  // 上链哈希
  /**
   * @example
   * 5533
   */
  txHash: string;
  // 上链时间
  txTime: number;
  // 链上外围设备ID
  /**
   * @example
   * 123123
   */
  chainPeripheralId?: string;
  // 外围设备ID
  /**
   * @example
   * 123123
   */
  peripheralId?: string;
  static names(): { [key: string]: string } {
    return {
      chainDeviceId: 'chain_device_id',
      content: 'content',
      deviceId: 'device_id',
      txHash: 'tx_hash',
      txTime: 'tx_time',
      chainPeripheralId: 'chain_peripheral_id',
      peripheralId: 'peripheral_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      chainDeviceId: 'string',
      content: 'string',
      deviceId: 'string',
      txHash: 'string',
      txTime: 'number',
      chainPeripheralId: 'string',
      peripheralId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 模块定位信息
export class ModuleLocator extends $tea.Model {
  // 模块定位信息：EKYT_MID / MODULE_NAME / CHANNEL_EXTERNAL_ID
  /**
   * @example
   * EKYT_MID
   */
  locatorType: string;
  // EKYT 模块 ID
  /**
   * @example
   * fda6f23a7767486d9d5f29e7567a2004
   */
  mid?: string;
  // 模块名称
  /**
   * @example
   * BLE
   */
  moduleName?: string;
  // channel 维度外部模块 ID
  /**
   * @example
   * 123456
   */
  externalId?: string;
  static names(): { [key: string]: string } {
    return {
      locatorType: 'locator_type',
      mid: 'mid',
      moduleName: 'module_name',
      externalId: 'external_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      locatorType: 'string',
      mid: 'string',
      moduleName: 'string',
      externalId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 品类目录项（I-0133）
export class OpenApiCategoryInfo extends $tea.Model {
  /**
   * @example
   * id_example
   */
  id: string;
  /**
   * @example
   * 测试产品
   */
  name: string;
  /**
   * @example
   * undefined
   */
  serviceForms: string[];
  /**
   * @example
   * undefined
   */
  networkModes: string[];
  /**
   * @example
   * undefined
   */
  activationTypes: string[];
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      name: 'name',
      serviceForms: 'service_forms',
      networkModes: 'network_modes',
      activationTypes: 'activation_types',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'string',
      name: 'string',
      serviceForms: { 'type': 'array', 'itemType': 'string' },
      networkModes: { 'type': 'array', 'itemType': 'string' },
      activationTypes: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租赁合同信息
export class RentContractInfo extends $tea.Model {
  // 租赁合同ID
  /**
   * @example
   * 2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2
   */
  contractId: string;
  // 租约时间 
  /**
   * @example
   * 6个月 或 1年
   */
  leaseTime: string;
  // 入住时间
  /**
   * @example
   * 2006-01-02 15:04:05
   */
  checkinDate: string;
  // 退租时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  checkoutDate: string;
  static names(): { [key: string]: string } {
    return {
      contractId: 'contract_id',
      leaseTime: 'lease_time',
      checkinDate: 'checkin_date',
      checkoutDate: 'checkout_date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      contractId: 'string',
      leaseTime: 'string',
      checkinDate: 'string',
      checkoutDate: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// code,name
export class CodeListView extends $tea.Model {
  // 数据code
  /**
   * @example
   * ahog
   */
  dataCode: string;
  // 数据名称
  /**
   * @example
   * name
   */
  dataName: string;
  static names(): { [key: string]: string } {
    return {
      dataCode: 'data_code',
      dataName: 'data_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataCode: 'string',
      dataName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 凭证申请接口返回参数
export class CarKeyInitData extends $tea.Model {
  // IIFFAA 根密钥
  /**
   * @example
   * fs
   */
  rootPubKey: string;
  // IIFAA 设备唯一ID
  /**
   * @example
   * e2eer
   */
  tuid: string;
  // 业务密钥
  /**
   * @example
   * erw
   */
  bizPrivKey: string;
  // 设备唯一密钥
  /**
   * @example
   * fdsw
   */
  devicePrivKey: string;
  // 无感空车凭证
  /**
   * @example
   * rew
   */
  keyLessAuthy: string;
  static names(): { [key: string]: string } {
    return {
      rootPubKey: 'root_pub_key',
      tuid: 'tuid',
      bizPrivKey: 'biz_priv_key',
      devicePrivKey: 'device_priv_key',
      keyLessAuthy: 'key_less_authy',
    };
  }

  static types(): { [key: string]: any } {
    return {
      rootPubKey: 'string',
      tuid: 'string',
      bizPrivKey: 'string',
      devicePrivKey: 'string',
      keyLessAuthy: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// provision数据
export class Data extends $tea.Model {
  // provision数据
  /**
   * @example
   * 123XXX
   */
  provisionData: string;
  // 余量
  /**
   * @example
   * 0
   */
  remaining?: number;
  static names(): { [key: string]: string } {
    return {
      provisionData: 'provision_data',
      remaining: 'remaining',
    };
  }

  static types(): { [key: string]: any } {
    return {
      provisionData: 'string',
      remaining: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// JT设备所关联实体设备信息
export class RelatedEntity extends $tea.Model {
  // 所关联实体的类型
  /**
   * @example
   * COSTOMER_ENETITY
   */
  entityType: string;
  // 所关联实体的trustiot唯一ID
  /**
   * @example
   * 7006071575276187649
   */
  relatedEntityTrustiotId: number;
  static names(): { [key: string]: string } {
    return {
      entityType: 'entity_type',
      relatedEntityTrustiotId: 'related_entity_trustiot_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      entityType: 'string',
      relatedEntityTrustiotId: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备注册 请求对象
export class IotBasicDeviceRegisterInfo extends $tea.Model {
  // 设备规格
  /**
   * @example
   * xxx
   */
  deviceSpecs: string;
  // 设备型号
  /**
   * @example
   * xxx
   */
  deviceModel: string;
  // 设备名称
  /**
   * @example
   * test
   */
  deviceName: string;
  // 设备sn
  /**
   * @example
   * xx
   */
  deviceSn: string;
  // 设备标签
  /**
   * @example
   * telpo
   */
  nickName?: string;
  // 安装位置
  /**
   * @example
   * 杭州市
   */
  location?: string;
  // 设备扩展信息
  /**
   * @example
   * [{ "txHash" : "2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2" }]
   */
  deviceExt?: string;
  // 设备安全认证ID
  /**
   * @example
   * secid
   */
  secId?: string;
  static names(): { [key: string]: string } {
    return {
      deviceSpecs: 'device_specs',
      deviceModel: 'device_model',
      deviceName: 'device_name',
      deviceSn: 'device_sn',
      nickName: 'nick_name',
      location: 'location',
      deviceExt: 'device_ext',
      secId: 'sec_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceSpecs: 'string',
      deviceModel: 'string',
      deviceName: 'string',
      deviceSn: 'string',
      nickName: 'string',
      location: 'string',
      deviceExt: 'string',
      secId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 模块版本上报数据信息
export class ModuleVersionItem extends $tea.Model {
  // 模块定位信息
  /**
   * @example
   * undefined
   */
  moduleLocator?: ModuleLocator;
  // 当前模块版本号
  /**
   * @example
   * 1.0.0
   */
  version?: string;
  static names(): { [key: string]: string } {
    return {
      moduleLocator: 'module_locator',
      version: 'version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      moduleLocator: ModuleLocator,
      version: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 客户自定义实体
export class CustomEntityInfo extends $tea.Model {
  // 客户自定义实体类型，默认为JSSDK_ACCOUNT
  /**
   * @example
   * JSSDK_ACCOUNT
   */
  customerEntityType: string;
  // 客户自定义实体内容
  /**
   * @example
   * {...}
   */
  customerEntityContent: string;
  static names(): { [key: string]: string } {
    return {
      customerEntityType: 'customer_entity_type',
      customerEntityContent: 'customer_entity_content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      customerEntityType: 'string',
      customerEntityContent: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 创建xr用户通行证结果信息
export class XrUserTicketResultInfo extends $tea.Model {
  // xr通行证资源池名称
  /**
   * @example
   * 资源池001
   */
  xrTicketPoolName: string;
  // 购买数量，失败列表有值
  /**
   * @example
   * 10
   */
  count?: number;
  // 失败原因，失败列表有值
  /**
   * @example
   * 参数错误
   */
  errorMsg?: string;
  // 通行证编号，成功列表有值
  /**
   * @example
   * 123123
   */
  xrTicketCode?: string;
  static names(): { [key: string]: string } {
    return {
      xrTicketPoolName: 'xr_ticket_pool_name',
      count: 'count',
      errorMsg: 'error_msg',
      xrTicketCode: 'xr_ticket_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      xrTicketPoolName: 'string',
      count: 'number',
      errorMsg: 'string',
      xrTicketCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备重置结果
export class AiDeviceResetResult extends $tea.Model {
  // 重置id
  /**
   * @example
   * 11223344556778899
   */
  resetId: string;
  // 终态/受理状态：CLOUD_CLEARED / PENDING_PUSH / FAILED
  /**
   * @example
   * CLOUD_CLEARED
   */
  status: string;
  // 设备id
  /**
   * @example
   * 11223344556778899
   */
  deviceId: string;
  // 处理信息描述
  /**
   * @example
   * 处理信息描述
   */
  message?: string;
  static names(): { [key: string]: string } {
    return {
      resetId: 'reset_id',
      status: 'status',
      deviceId: 'device_id',
      message: 'message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      resetId: 'string',
      status: 'string',
      deviceId: 'string',
      message: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// PurchaseOrderInfoDetail 
export class PurchaseOrderInfoDetail extends $tea.Model {
  // 租赁订单号
  // 
  /**
   * @example
   * dadadasda
   */
  orderNumber: string;
  // 收货人姓名
  // 
  /**
   * @example
   * 立敢
   */
  consigneeName: string;
  // 收货人身份证号
  /**
   * @example
   * 424234324324234
   */
  consigneeIdNumber: string;
  // 收货人手机号
  // 
  /**
   * @example
   * 13400113344
   */
  consigneePhone: string;
  // 收货人地址
  /**
   * @example
   * 北京市海淀区XXXXXXXX
   */
  consigneeAddress: string;
  // 供货商名称
  // 
  /**
   * @example
   * fsafsafaf
   */
  supplierName: string;
  // 供货商租户id
  // 
  /**
   * @example
   * fsffafaf
   */
  supplierId: string;
  // 采购商id
  // 
  /**
   * @example
   * fafsafaf
   */
  leaseId: string;
  // 商品信息列表
  goodsIdAndCount: GoodsIdAndCount[];
  static names(): { [key: string]: string } {
    return {
      orderNumber: 'order_number',
      consigneeName: 'consignee_name',
      consigneeIdNumber: 'consignee_id_number',
      consigneePhone: 'consignee_phone',
      consigneeAddress: 'consignee_address',
      supplierName: 'supplier_name',
      supplierId: 'supplier_id',
      leaseId: 'lease_id',
      goodsIdAndCount: 'goods_id_and_count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      orderNumber: 'string',
      consigneeName: 'string',
      consigneeIdNumber: 'string',
      consigneePhone: 'string',
      consigneeAddress: 'string',
      supplierName: 'string',
      supplierId: 'string',
      leaseId: 'string',
      goodsIdAndCount: { 'type': 'array', 'itemType': GoodsIdAndCount },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 授权返回实体
export class GrantDeviceInfo extends $tea.Model {
  // 授权ID
  /**
   * @example
   * 00000001
   */
  deviceId: string;
  // 授权ID
  /**
   * @example
   * m6XFxJeTpllXZQ3BEZCyhovWZjoiCqqW
   */
  authRecordId: string;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      authRecordId: 'auth_record_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      authRecordId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic发布批次信息
export class IotbasicReleaseOrderInfo extends $tea.Model {
  // 应用名称
  /**
   * @example
   * 应用名称
   */
  apkName: string;
  // 应用版本号
  /**
   * @example
   * apkVersion
   */
  apkVersion: string;
  // 工单id
  /**
   * @example
   * orderId
   */
  orderId: string;
  // 工单名称
  /**
   * @example
   * orderName
   */
  orderName: string;
  // 发布批次状态
  // 升级中：IN_PROGRESS
  // 取消中：CANCELING
  // 部分成功：PARTIAL_SUCCESS
  // 部分失败：PARTIAL_FAILED
  // 部分取消：PARTIAL_CANCELED
  // 全部成功：ALL_SUCCESS
  // 全部失败：ALL_FAILED
  // 全部取消：ALL_CANCELED
  /**
   * @example
   * IN_PROGRESS
   */
  status: string;
  // 发布时间
  /**
   * @example
   * 2024-06-06 11:11:11
   */
  releaseTime: string;
  // 设备升级总数
  releaseTotal: number;
  // 设备升级完成数
  releaseFinished: number;
  // 工单状态变更时间
  /**
   * @example
   * 2024-06-06 11:11:11
   */
  statusChangeTime: string;
  static names(): { [key: string]: string } {
    return {
      apkName: 'apk_name',
      apkVersion: 'apk_version',
      orderId: 'order_id',
      orderName: 'order_name',
      status: 'status',
      releaseTime: 'release_time',
      releaseTotal: 'release_total',
      releaseFinished: 'release_finished',
      statusChangeTime: 'status_change_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      apkName: 'string',
      apkVersion: 'string',
      orderId: 'string',
      orderName: 'string',
      status: 'string',
      releaseTime: 'string',
      releaseTotal: 'number',
      releaseFinished: 'number',
      statusChangeTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 知识库信息（I-0133）
export class OpenApiKbInfo extends $tea.Model {
  /**
   * @example
   * undefined
   */
  kbId: string;
  // 映射kbName
  /**
   * @example
   * undefined
   */
  name: string;
  // 映射kbDescription
  /**
   * @example
   * undefined
   */
  description?: string;
  // 枚举:OFFICIAL,CUSTOM
  /**
   * @example
   * undefined
   */
  provider: string;
  /**
   * @example
   * undefined
   */
  enable: boolean;
  // 映射docCount
  /**
   * @example
   * undefined
   */
  contentCount: number;
  /**
   * @example
   * undefined
   */
  paragraphCount: number;
  // 沿现有关联查询聚合；不新增版本账本
  /**
   * @example
   * undefined
   */
  associatedProductKeys: string[];
  // 归属实例ID（按实例创建的知识库）；租户范围库为 null
  /**
   * @example
   * undefined
   */
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      kbId: 'kb_id',
      name: 'name',
      description: 'description',
      provider: 'provider',
      enable: 'enable',
      contentCount: 'content_count',
      paragraphCount: 'paragraph_count',
      associatedProductKeys: 'associated_product_keys',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      kbId: 'string',
      name: 'string',
      description: 'string',
      provider: 'string',
      enable: 'boolean',
      contentCount: 'number',
      paragraphCount: 'number',
      associatedProductKeys: { 'type': 'array', 'itemType': 'string' },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// AI仪表下发请求响应
export class AiPanelPushResponse extends $tea.Model {
  // 是否已成功进入设备下发链路
  /**
   * @example
   * true
   */
  accepted?: boolean;
  // 任务标识，与请求消息标识一致
  /**
   * @example
   * ac1002c017876357242061390225
   */
  taskId?: string;
  static names(): { [key: string]: string } {
    return {
      accepted: 'accepted',
      taskId: 'task_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      accepted: 'boolean',
      taskId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic项目空间信息
export class ProjectSpaceInfo extends $tea.Model {
  // 项目名称
  /**
   * @example
   * 温控节能
   */
  projectName: string;
  // 项目编码
  /**
   * @example
   * TEMP_CONTROL
   */
  projectCode: string;
  // 项目描述
  /**
   * @example
   * 这是描述
   */
  projectDesc?: string;
  static names(): { [key: string]: string } {
    return {
      projectName: 'project_name',
      projectCode: 'project_code',
      projectDesc: 'project_desc',
    };
  }

  static types(): { [key: string]: any } {
    return {
      projectName: 'string',
      projectCode: 'string',
      projectDesc: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 查询交易结果信息
export class QueryTransactionResultInfo extends $tea.Model {
  // 区块hash
  /**
   * @example
   * 123
   */
  blockHash?: string;
  // 父区块hash
  /**
   * @example
   * 123
   */
  parentBlockHash?: string;
  // 交易时间戳
  /**
   * @example
   * 123
   */
  timestamp?: string;
  // 该交易所能消耗的最大gas
  gas?: number;
  // 交易发起方账户
  /**
   * @example
   * 123
   */
  from?: string;
  // 交易接收方账户
  /**
   * @example
   * 123
   */
  to?: string;
  // 交易类型
  /**
   * @example
   * 123
   */
  txType?: string;
  // 交易返回的数据
  data?: QueryChainDataTransactionResultData;
  static names(): { [key: string]: string } {
    return {
      blockHash: 'block_hash',
      parentBlockHash: 'parent_block_hash',
      timestamp: 'timestamp',
      gas: 'gas',
      from: 'from',
      to: 'to',
      txType: 'tx_type',
      data: 'data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      blockHash: 'string',
      parentBlockHash: 'string',
      timestamp: 'string',
      gas: 'number',
      from: 'string',
      to: 'string',
      txType: 'string',
      data: QueryChainDataTransactionResultData,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备模块版本明细
export class OtaModuleVersionItemResponse extends $tea.Model {
  // 对外模块定位信息
  /**
   * @example
   * undefined
   */
  moduleLocator?: ModuleLocator;
  // 设备最近一次被接受的上报版本号
  /**
   * @example
   * 1.0.0
   */
  version?: string;
  // 设备上报时间戳，单位毫秒。
  /**
   * @example
   * 设备上报时间戳，单位毫秒。
   */
  reportedAt?: string;
  static names(): { [key: string]: string } {
    return {
      moduleLocator: 'module_locator',
      version: 'version',
      reportedAt: 'reported_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      moduleLocator: ModuleLocator,
      version: 'string',
      reportedAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链存证请求结构体
export class EvidenceStorageReq extends $tea.Model {
  // 业务数据，原文上链，或者加密（label若为CRYPTO）上链，上链后的业务数据，通过授权可被区块链其他业务方查询
  /**
   * @example
   * [{"content":"{业务数据}","label":"CRYPTO","timestamp":0}]
   */
  bizData?: string;
  // 不同上链方式
  // 空/"": 默认
  // "TTTS": 溯源
  // "IOTPAY": 支付
  // "CZ": 存证
  // "RAW":文本
  /**
   * @example
   * "CZ"
   */
  category: string;
  // 上链实体id(设备/空间)
  // 不可和project_uid同时为空
  /**
   * @example
   * "did:iot:a9147bd2b83d4732b56dc06b346588f5619f80a2d4d2412fab535cbd37293a00"
   */
  iotDid?: string;
  // 需要上链的证据的哈希值
  /**
   * @example
   * "ace1213412313"
   */
  hash?: string;
  // 上链的附属信息
  /**
   * @example
   * "附属信息json"
   */
  metaJson?: string;
  // 上链的项目id,
  // 不可和iot_did同时为空
  /**
   * @example
   * "上链的项目id"
   */
  projectUid?: string;
  static names(): { [key: string]: string } {
    return {
      bizData: 'biz_data',
      category: 'category',
      iotDid: 'iot_did',
      hash: 'hash',
      metaJson: 'meta_json',
      projectUid: 'project_uid',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizData: 'string',
      category: 'string',
      iotDid: 'string',
      hash: 'string',
      metaJson: 'string',
      projectUid: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic项目品类信息
export class CategoryInfo extends $tea.Model {
  // 品类名称
  /**
   * @example
   * 电力仪表
   */
  categoryName: string;
  // 品类编码
  /**
   * @example
   * ant_power_meter
   */
  categoryCode: string;
  // 描述内容
  /**
   * @example
   * 这是描述
   */
  remark?: string;
  // 行业
  /**
   * @example
   * 工业
   */
  industry: string;
  // 场景
  /**
   * @example
   * 智能工业
   */
  scene: string;
  static names(): { [key: string]: string } {
    return {
      categoryName: 'category_name',
      categoryCode: 'category_code',
      remark: 'remark',
      industry: 'industry',
      scene: 'scene',
    };
  }

  static types(): { [key: string]: any } {
    return {
      categoryName: 'string',
      categoryCode: 'string',
      remark: 'string',
      industry: 'string',
      scene: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 清单访问范围项：一个场景及其允许访问的目标 ID 集合
export class AccessScopeItem extends $tea.Model {
  // 场景码。范围项归属的业务场景，同一请求内可以出现多个不同场景的范围项。
  /**
   * @example
   * SCENE_001
   */
  scene: string;
  // 访问目标 ID 清单
  /**
   * @example
   * ["dev-8801","dev-8802"]
   */
  targets: string[];
  static names(): { [key: string]: string } {
    return {
      scene: 'scene',
      targets: 'targets',
    };
  }

  static types(): { [key: string]: any } {
    return {
      scene: 'string',
      targets: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// Agent挂载知识库项（IoTAgent kb.list 响应 items 元素）
export class OpenApiKbMountItem extends $tea.Model {
  // 知识库ID
  /**
   * @example
   * 7470569204104081408
   */
  kbId: string;
  // 映射kbName
  /**
   * @example
   * 产品使用手册
   */
  name: string;
  // 映射kbDescription
  /**
   * @example
   * 产品使用说明与FAQ
   */
  description?: string;
  // 枚举:OFFICIAL,CUSTOM
  /**
   * @example
   * OFFICIAL
   */
  provider: string;
  static names(): { [key: string]: string } {
    return {
      kbId: 'kb_id',
      name: 'name',
      description: 'description',
      provider: 'provider',
    };
  }

  static types(): { [key: string]: any } {
    return {
      kbId: 'string',
      name: 'string',
      description: 'string',
      provider: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 实体上链数据
export class EntityChainData extends $tea.Model {
  // 实体ID
  /**
   * @example
   * 123456
   */
  entityId: string;
  // 数据原文
  /**
   * @example
   * content
   */
  content: string;
  // 数据原文对应的签名
  /**
   * @example
   * 1ac3dfe2
   */
  sign: string;
  // 数据原文上链哈希
  /**
   * @example
   * 1f2a9ec2b
   */
  txHash: string;
  static names(): { [key: string]: string } {
    return {
      entityId: 'entity_id',
      content: 'content',
      sign: 'sign',
      txHash: 'tx_hash',
    };
  }

  static types(): { [key: string]: any } {
    return {
      entityId: 'string',
      content: 'string',
      sign: 'string',
      txHash: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 数据模型
export class DataModel extends $tea.Model {
  //  数据模型Id
  /**
   * @example
   * 112233
   */
  dataModelId: string;
  // 数据模型名称
  /**
   * @example
   * 检测设备模型
   */
  dataModelName?: string;
  // 数据模型
  /**
   * @example
   * {          "PIC-URL": {                 "type": "string",                 "require":false              } }
   */
  dataModel: string;
  // 数据模型类别
  /**
   * @example
   * ORDER
   */
  bizType?: string;
  // 用户自定义版本
  /**
   * @example
   * V1.0
   */
  customerVersion?: string;
  // 数据样例
  /**
   * @example
   * {"name":"zhangsan"}
   */
  dataDemo?: string;
  static names(): { [key: string]: string } {
    return {
      dataModelId: 'data_model_id',
      dataModelName: 'data_model_name',
      dataModel: 'data_model',
      bizType: 'biz_type',
      customerVersion: 'customer_version',
      dataDemo: 'data_demo',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataModelId: 'string',
      dataModelName: 'string',
      dataModel: 'string',
      bizType: 'string',
      customerVersion: 'string',
      dataDemo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 溯源防伪码生成请求的响应数据
export class BaiQrcodeGenerateRespData extends $tea.Model {
  // 二维码的base64字符串
  /**
   * @example
   * /9j/4QyXRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEa......
   */
  generateResult: string;
  // 生成结果码
  /**
   * @example
   * 200
   */
  generateCode: string;
  // 用于异常场景下细化错误信息
  /**
   * @example
   * 码值不正确
   */
  generateMessage: string;
  // 生成失败时的解决方案，用于异常场景下细化错误信息
  /**
   * @example
   * 请调整码值重试
   */
  unableGenerateSolution: string;
  static names(): { [key: string]: string } {
    return {
      generateResult: 'generate_result',
      generateCode: 'generate_code',
      generateMessage: 'generate_message',
      unableGenerateSolution: 'unable_generate_solution',
    };
  }

  static types(): { [key: string]: any } {
    return {
      generateResult: 'string',
      generateCode: 'string',
      generateMessage: 'string',
      unableGenerateSolution: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// xr通行证批量创建成功列表
export class XrTicketPoolSuccessList extends $tea.Model {
  // 租户id
  /**
   * @example
   * 租户id
   */
  tenantId: string;
  // 资源id
  /**
   * @example
   * 资源id
   */
  resourceId: string;
  // 有效期
  /**
   * @example
   * 2022-10-02
   */
  validTime: string;
  // 体验时长
  /**
   * @example
   * 60(单位分)
   */
  testTime: number;
  // vr设备集合
  /**
   * @example
   * json或数组
   */
  xrApps?: string;
  // 券池最大数
  /**
   * @example
   * 200
   */
  maxPoolCount: number;
  // 券池名称
  /**
   * @example
   * 券池名称
   */
  xrTicketPoolName: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType: string;
  static names(): { [key: string]: string } {
    return {
      tenantId: 'tenant_id',
      resourceId: 'resource_id',
      validTime: 'valid_time',
      testTime: 'test_time',
      xrApps: 'xr_apps',
      maxPoolCount: 'max_pool_count',
      xrTicketPoolName: 'xr_ticket_pool_name',
      xrVerificationType: 'xr_verification_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenantId: 'string',
      resourceId: 'string',
      validTime: 'string',
      testTime: 'number',
      xrApps: 'string',
      maxPoolCount: 'number',
      xrTicketPoolName: 'string',
      xrVerificationType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 智能体信息视图对象
export class AgentInfoVO extends $tea.Model {
  // 智能体ID
  /**
   * @example
   * 7265889323732762624
   */
  agentId: string;
  // 智能体名称
  /**
   * @example
   * 小蚁
   */
  agentName: string;
  // 语言编码
  /**
   * @example
   * zh
   */
  langCode: string;
  // 音色ID
  /**
   * @example
   * longjing_v2
   */
  ttsVoiceId: string;
  // 系统提示词
  /**
   * @example
   * 你是一个某某智能体
   */
  systemPrompt: string;
  // 可选模型列表
  /**
   * @example
   * [{"label":"qwen-plus","value":"qwen-plus"},{"label":"glm4.7","value":"glm4.7"},{"label":"glm5","value":"glm5"}]
   */
  llmModelList?: DictionaryInfoBO[];
  // 可选音色列表
  /**
   * @example
   * [{"label":"甜甜（女声普通话）","value":"Tina"},{"label":"拉迪奥·戈尔（男声葡萄牙语）","value":"Radio Gol"}]
   */
  ttsVoiceList?: DictionaryInfoBO[];
  // 可选语言列表
  /**
   * @example
   * [{"label": "中文","value": "zh"},{"label": "英文","value": "en"}]
   */
  languageList?: DictionaryInfoBO[];
  // 父模板智能体名称
  /**
   * @example
   * 小蚁模板
   */
  parentTemplateAgentName?: string;
  static names(): { [key: string]: string } {
    return {
      agentId: 'agent_id',
      agentName: 'agent_name',
      langCode: 'lang_code',
      ttsVoiceId: 'tts_voice_id',
      systemPrompt: 'system_prompt',
      llmModelList: 'llm_model_list',
      ttsVoiceList: 'tts_voice_list',
      languageList: 'language_list',
      parentTemplateAgentName: 'parent_template_agent_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      agentId: 'string',
      agentName: 'string',
      langCode: 'string',
      ttsVoiceId: 'string',
      systemPrompt: 'string',
      llmModelList: { 'type': 'array', 'itemType': DictionaryInfoBO },
      ttsVoiceList: { 'type': 'array', 'itemType': DictionaryInfoBO },
      languageList: { 'type': 'array', 'itemType': DictionaryInfoBO },
      parentTemplateAgentName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// AiAgentThingModelData
export class AiAgentThingModelData extends $tea.Model {
  dataId: string;
  userId: string;
  deviceId?: string;
  featureId: string;
  reportTime: string;
  content: string;
  static names(): { [key: string]: string } {
    return {
      dataId: 'data_id',
      userId: 'user_id',
      deviceId: 'device_id',
      featureId: 'feature_id',
      reportTime: 'report_time',
      content: 'content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataId: 'string',
      userId: 'string',
      deviceId: 'string',
      featureId: 'string',
      reportTime: 'string',
      content: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 要素关系信息
export class AssetElementRelationInfo extends $tea.Model {
  // 来源要素ID
  /**
   * @example
   * 112233
   */
  sourceElementId: string;
  // 目标要素ID
  /**
   * @example
   * 112233
   */
  targetElementId: string;
  // 关联类型
  /**
   * @example
   * 1
   */
  relationType: number;
  // 关联依据类型
  /**
   * @example
   * NORMAL
   */
  relationDependencyType?: string;
  // 关联依据
  /**
   * @example
   * {...}
   */
  relationDependency?: string;
  // 项目ID
  /**
   * @example
   * 112233
   */
  projectId: string;
  // 来源要素名称
  /**
   * @example
   * 来源要素
   */
  sourceElementName: string;
  // 目标要素名称
  /**
   * @example
   * 目标要素
   */
  targetElementName: string;
  static names(): { [key: string]: string } {
    return {
      sourceElementId: 'source_element_id',
      targetElementId: 'target_element_id',
      relationType: 'relation_type',
      relationDependencyType: 'relation_dependency_type',
      relationDependency: 'relation_dependency',
      projectId: 'project_id',
      sourceElementName: 'source_element_name',
      targetElementName: 'target_element_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      sourceElementId: 'string',
      targetElementId: 'string',
      relationType: 'number',
      relationDependencyType: 'string',
      relationDependency: 'string',
      projectId: 'string',
      sourceElementName: 'string',
      targetElementName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备注册失败对象
export class IotBasicDeviceRegisterFail extends $tea.Model {
  // 设备名称
  /**
   * @example
   * 12321321
   */
  deviceName: string;
  // 设备sn
  /**
   * @example
   * 2088xx
   */
  deviceSn: string;
  // 错误编码
  /**
   * @example
   * code
   */
  code: string;
  // 错误描述
  /**
   * @example
   * message
   */
  message: string;
  static names(): { [key: string]: string } {
    return {
      deviceName: 'device_name',
      deviceSn: 'device_sn',
      code: 'code',
      message: 'message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceName: 'string',
      deviceSn: 'string',
      code: 'string',
      message: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备信息
export class Device extends $tea.Model {
  // 设备ID，一般是设备的出厂编码或业务上的资产ID
  /**
   * @example
   * 123ABC
   */
  deviceId: string;
  // 数据模型Id
  /**
   * @example
   * 112233
   */
  deviceDataModelId: string;
  // 场景码
  /**
   * @example
   * SCENE1
   */
  scene: string;
  // imei号
  /**
   * @example
   * 223344
   */
  deviceImei: string;
  // 设备名称
  /**
   * @example
   * 设备1号
   */
  deviceName?: string;
  // 设备厂商名称
  /**
   * @example
   * 浙江一厂
   */
  corpName?: string;
  // 设备ICCID
  // 
  // 
  /**
   * @example
   * a1234
   */
  deviceIccid?: string;
  // 设备扩展信息
  /**
   * @example
   * {“”:""}
   */
  extraInfo?: string;
  // 设备链上Id
  /**
   * @example
   * 223344
   */
  chainDeviceId: string;
  // 上链哈希
  /**
   * @example
   * 3344
   */
  txHash: string;
  // 上链时间
  /**
   * @example
   * 224455
   */
  txTime: number;
  // 设备类型编码，必填，对应资管平台中的设备类型 
  // 
  // 枚举值：
  // 
  // 车辆 1000 
  // 车辆 四轮车 1001 
  // 车辆 四轮车 纯电四轮车 1002 
  // 车辆 四轮车 混动四轮车 1003 
  // 车辆 四轮车 燃油四轮车 1004 
  // 车辆 两轮车 1011 
  // 车辆 两轮车 两轮单车 1012 
  // 车辆 两轮车 两轮助力车 1013 
  // 
  // 换电柜 2000 
  // 换电柜 二轮车换电柜 2001 
  // 
  // 电池 3000 
  // 电池 磷酸铁电池 3001 
  // 电池 三元锂电池 3002 
  // 
  // 回收设备 4000 
  // 
  // 垃圾分类回收 4001 
  // 
  // 洗车机 5000
  /**
   * @example
   * 5000
   */
  deviceTypeCode: number;
  // 单价
  /**
   * @example
   * 1000
   */
  initialPrice: number;
  // 投放时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  releaseTime: string;
  // 出厂时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  factoryTime: string;
  // 设备状态，取值范围：NORMAL、OFFLINE、UNREGISTER
  /**
   * @example
   * NORMAL
   */
  deviceStatus?: string;
  // 可信设备ID
  /**
   * @example
   * 7006071575276187649
   */
  trustiotDeviceId: number;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      deviceDataModelId: 'device_data_model_id',
      scene: 'scene',
      deviceImei: 'device_imei',
      deviceName: 'device_name',
      corpName: 'corp_name',
      deviceIccid: 'device_iccid',
      extraInfo: 'extra_info',
      chainDeviceId: 'chain_device_id',
      txHash: 'tx_hash',
      txTime: 'tx_time',
      deviceTypeCode: 'device_type_code',
      initialPrice: 'initial_price',
      releaseTime: 'release_time',
      factoryTime: 'factory_time',
      deviceStatus: 'device_status',
      trustiotDeviceId: 'trustiot_device_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      deviceDataModelId: 'string',
      scene: 'string',
      deviceImei: 'string',
      deviceName: 'string',
      corpName: 'string',
      deviceIccid: 'string',
      extraInfo: 'string',
      chainDeviceId: 'string',
      txHash: 'string',
      txTime: 'number',
      deviceTypeCode: 'number',
      initialPrice: 'number',
      releaseTime: 'string',
      factoryTime: 'string',
      deviceStatus: 'string',
      trustiotDeviceId: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 一次真实模型调用的结算明细
export class TurnUsageModelCall extends $tea.Model {
  // 模型调用唯一标识，用于对账
  /**
   * @example
   * undefined
   */
  modelCallId: string;
  // 模型名
  /**
   * @example
   * undefined
   */
  model?: string;
  // 调用执行状态：COMPLETED/FAILED/CANCELLED/UNKNOWN，不决定是否计费
  /**
   * @example
   * undefined
   */
  status: string;
  // 输入 token
  /**
   * @example
   * undefined
   */
  inputTokens?: number;
  // 输出 token
  /**
   * @example
   * undefined
   */
  outputTokens?: number;
  // token 总量
  /**
   * @example
   * undefined
   */
  totalTokens?: number;
  // 推理 token；未知不返回
  /**
   * @example
   * undefined
   */
  reasoningTokens?: number;
  // 缓存命中 token；未知不返回
  /**
   * @example
   * undefined
   */
  cachedReadTokens?: number;
  // 缓存写入 token；未知不返回
  /**
   * @example
   * undefined
   */
  cachedWriteTokens?: number;
  // 本次模型调用耗时（毫秒）
  /**
   * @example
   * undefined
   */
  modelDurationMs?: number;
  static names(): { [key: string]: string } {
    return {
      modelCallId: 'model_call_id',
      model: 'model',
      status: 'status',
      inputTokens: 'input_tokens',
      outputTokens: 'output_tokens',
      totalTokens: 'total_tokens',
      reasoningTokens: 'reasoning_tokens',
      cachedReadTokens: 'cached_read_tokens',
      cachedWriteTokens: 'cached_write_tokens',
      modelDurationMs: 'model_duration_ms',
    };
  }

  static types(): { [key: string]: any } {
    return {
      modelCallId: 'string',
      model: 'string',
      status: 'string',
      inputTokens: 'number',
      outputTokens: 'number',
      totalTokens: 'number',
      reasoningTokens: 'number',
      cachedReadTokens: 'number',
      cachedWriteTokens: 'number',
      modelDurationMs: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 额度消耗聚合项（I-0133）
export class OpenApiQuotaConsumptionItem extends $tea.Model {
  /**
   * @example
   * 2026-11-17T00:00:00+08:00
   */
  periodStart: string;
  /**
   * @example
   * 2026-11-17T00:00:00+08:00
   */
  periodEnd: string;
  // 实际可靠统计区间起点；未覆盖为null
  /**
   * @example
   * undefined
   */
  countedFrom: string;
  // 实际可靠统计区间终点，不晚于asOf；未覆盖为null
  /**
   * @example
   * undefined
   */
  countedTo: string;
  // 整个周期的已提交扣款流水有可靠覆盖；不代表所有运行消费已发送结算
  /**
   * @example
   * undefined
   */
  complete: boolean;
  // CONSUME毛消费；部分覆盖仅统计countedFrom/to，无可靠覆盖为null，不补0
  /**
   * @example
   * undefined
   */
  used: number;
  // 枚举:QUOTA_POINT
  /**
   * @example
   * undefined
   */
  unit: string;
  static names(): { [key: string]: string } {
    return {
      periodStart: 'period_start',
      periodEnd: 'period_end',
      countedFrom: 'counted_from',
      countedTo: 'counted_to',
      complete: 'complete',
      used: 'used',
      unit: 'unit',
    };
  }

  static types(): { [key: string]: any } {
    return {
      periodStart: 'string',
      periodEnd: 'string',
      countedFrom: 'string',
      countedTo: 'string',
      complete: 'boolean',
      used: 'number',
      unit: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 统一物联产品响应
export class IotxProductResponse extends $tea.Model {
  // 主键id
  /**
   * @example
   * 636804107650338816
   */
  id?: string;
  // 租户id
  /**
   * @example
   * POPVPRVV
   */
  tenantId?: string;
  // 行业id
  /**
   * @example
   * 607848084638142464
   */
  industryId?: string;
  // 行业名称
  /**
   * @example
   * 行业名称
   */
  industryName?: string;
  // 品类id
  /**
   * @example
   * 607848648444874752
   */
  categoryId?: string;
  // 品类名称
  /**
   * @example
   * 品类名称
   */
  categoryName?: string;
  // 可信物联唯一产品标识
  /**
   * @example
   * B7uwSpw2dAaxhZ8nJt
   */
  trustProductKey?: string;
  // 三方物联网平台产品productKey
  /**
   * @example
   * k03iddJl20m
   */
  productKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // 产品秘钥
  /**
   * @example
   * 1wugvASuxxxxxxxxxx
   */
  productSecret?: string;
  // 节点类型：0-直连设备、1-网关设备、2-网关子设备
  /**
   * @example
   * 0
   */
  nodeType?: number;
  // 联网方式：0-wifi、1-蜂窝、2-以太网、3-蓝牙、4-蓝牙+蜂窝网络
  /**
   * @example
   * 0
   */
  netType?: number;
  // 产品协议：MQTT\CoAP
  /**
   * @example
   * MQTT
   */
  productProtocol?: string;
  // 接入网关协议:0-ZigBee协议、1-BLE协议、2-Modbus
  /**
   * @example
   * 0
   */
  protocolType?: string;
  // 数据格式：0-Alink Json、1-自定义透传
  /**
   * @example
   * 0
   */
  dataFormat?: string;
  // 认证类型：默认不认证
  /**
   * @example
   * 0
   */
  authType?: number;
  // 数据校验级别：0-免校验、1-弱校验
  /**
   * @example
   * 0
   */
  validateType?: number;
  // 发布状态：0-未发布、1-已发布
  /**
   * @example
   * 0
   */
  publishStatus?: number;
  // 业务来源：ekyt-数字钥匙、trust-可信上链、ai_hardware-AI硬件
  /**
   * @example
   * ekyt
   */
  bizSource?: string;
  // 产品的状态：0-开发中、1-已发布
  /**
   * @example
   * 0
   */
  productStatus?: number;
  // 关联客户id
  /**
   * @example
   * SAIGE
   */
  customerId?: string;
  // 可信物联实例Id
  /**
   * @example
   * 8ws7jeelei
   */
  trustInstanceId?: string;
  // 平台类型：0-alicloud、1-tuyaAli、2-自管
  /**
   * @example
   * 1
   */
  iotPlatform?: number;
  // 产品描述
  /**
   * @example
   * 产品描述
   */
  description?: string;
  // 产品物模型
  /**
   * @example
   * 产品物模型
   */
  thingModel?: string;
  // 是否启用动态注册：0-关闭动态注册、1-启用动态注册(仅支持涂鸦平台)
  /**
   * @example
   * 0
   */
  enableDynReg?: number;
  // 创建时间
  /**
   * @example
   * 1783389225000
   */
  gmtCreate?: string;
  // 更新时间
  /**
   * @example
   * 1783389225000
   */
  gmtModified?: string;
  // 租户名称
  /**
   * @example
   * 租户名称
   */
  tenantName?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      tenantId: 'tenant_id',
      industryId: 'industry_id',
      industryName: 'industry_name',
      categoryId: 'category_id',
      categoryName: 'category_name',
      trustProductKey: 'trust_product_key',
      productKey: 'product_key',
      productName: 'product_name',
      productSecret: 'product_secret',
      nodeType: 'node_type',
      netType: 'net_type',
      productProtocol: 'product_protocol',
      protocolType: 'protocol_type',
      dataFormat: 'data_format',
      authType: 'auth_type',
      validateType: 'validate_type',
      publishStatus: 'publish_status',
      bizSource: 'biz_source',
      productStatus: 'product_status',
      customerId: 'customer_id',
      trustInstanceId: 'trust_instance_id',
      iotPlatform: 'iot_platform',
      description: 'description',
      thingModel: 'thing_model',
      enableDynReg: 'enable_dyn_reg',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      tenantName: 'tenant_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'string',
      tenantId: 'string',
      industryId: 'string',
      industryName: 'string',
      categoryId: 'string',
      categoryName: 'string',
      trustProductKey: 'string',
      productKey: 'string',
      productName: 'string',
      productSecret: 'string',
      nodeType: 'number',
      netType: 'number',
      productProtocol: 'string',
      protocolType: 'string',
      dataFormat: 'string',
      authType: 'number',
      validateType: 'number',
      publishStatus: 'number',
      bizSource: 'string',
      productStatus: 'number',
      customerId: 'string',
      trustInstanceId: 'string',
      iotPlatform: 'number',
      description: 'string',
      thingModel: 'string',
      enableDynReg: 'number',
      gmtCreate: 'string',
      gmtModified: 'string',
      tenantName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 菜鸟设备监控信息获取请求体
export class ScfLeaseEqpInfoQueryRequest extends $tea.Model {
  // 设备识别号
  /**
   * @example
   * 10010100101
   */
  deviceNo: string;
  // 运营日期
  /**
   * @example
   * 2021-07-20 11:34:00
   */
  operationDate: string;
  static names(): { [key: string]: string } {
    return {
      deviceNo: 'device_no',
      operationDate: 'operation_date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceNo: 'string',
      operationDate: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 用户通行证详情
export class XrUserTicketDetail extends $tea.Model {
  // 业务类型
  /**
   * @example
   * XR_LEASE
   */
  bizScene: string;
  // 所属客户
  /**
   * @example
   * QWERTYUI
   */
  tenantId: string;
  // 用户通行证编码
  /**
   * @example
   * 8613356
   */
  xrTicketCode: string;
  // xr通行证资源池名称
  /**
   * @example
   * 资源池001
   */
  xrTicketPoolName: string;
  // 用户id
  /**
   * @example
   * 2088**
   */
  userId: string;
  // 资源id
  /**
   * @example
   * xsadds
   */
  resourceId: string;
  // 资源名称
  /**
   * @example
   * 资源001
   */
  resourceName: string;
  // 用户通行证状态
  /**
   * @example
   * 待核销
   */
  status: string;
  // 有效期
  /**
   * @example
   * 2023-03-28
   */
  validTime: string;
  // 实例id
  /**
   * @example
   * 86871
   */
  instanceId?: string;
  // 核销时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  xrVerificationTime?: string;
  // 体验开始时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  sampleStartTime?: string;
  // 体验结束时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  sampleEndTime?: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType: string;
  // 实例名称
  /**
   * @example
   * 实例001
   */
  instanceName?: string;
  // 体验时长，分
  /**
   * @example
   * 60
   */
  testTime: number;
  // vr应用集合
  /**
   * @example
   * vr应用集合
   */
  xrApps?: string;
  static names(): { [key: string]: string } {
    return {
      bizScene: 'biz_scene',
      tenantId: 'tenant_id',
      xrTicketCode: 'xr_ticket_code',
      xrTicketPoolName: 'xr_ticket_pool_name',
      userId: 'user_id',
      resourceId: 'resource_id',
      resourceName: 'resource_name',
      status: 'status',
      validTime: 'valid_time',
      instanceId: 'instance_id',
      xrVerificationTime: 'xr_verification_time',
      sampleStartTime: 'sample_start_time',
      sampleEndTime: 'sample_end_time',
      xrVerificationType: 'xr_verification_type',
      instanceName: 'instance_name',
      testTime: 'test_time',
      xrApps: 'xr_apps',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizScene: 'string',
      tenantId: 'string',
      xrTicketCode: 'string',
      xrTicketPoolName: 'string',
      userId: 'string',
      resourceId: 'string',
      resourceName: 'string',
      status: 'string',
      validTime: 'string',
      instanceId: 'string',
      xrVerificationTime: 'string',
      sampleStartTime: 'string',
      sampleEndTime: 'string',
      xrVerificationType: 'string',
      instanceName: 'string',
      testTime: 'number',
      xrApps: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 附件信息
export class FileInfo extends $tea.Model {
  // 文件名称
  /**
   * @example
   * 文件名称
   */
  name: string;
  // 文件类型
  /**
   * @example
   * 文件类型
   */
  type: string;
  // oss地址
  /**
   * @example
   * oss地址
   */
  url: string;
  // 创建时间
  /**
   * @example
   * 11223344556778899
   */
  createdAt: number;
  // id
  /**
   * @example
   * 11223344556778899
   */
  id: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      type: 'type',
      url: 'url',
      createdAt: 'created_at',
      id: 'id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      type: 'string',
      url: 'string',
      createdAt: 'number',
      id: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品鉴定返回结果
export class BaiGoodsComparisonResponse extends $tea.Model {
  // 鉴定结果（REAL：为真   FAKE：为假   UNABLE_IDENTIFY：无法鉴定）
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  // 鉴定补充信息
  /**
   * @example
   * 鉴定成功
   */
  identificationMessage?: string;
  // 鉴定信息code
  /**
   * @example
   * 200
   */
  identificationCode?: string;
  static names(): { [key: string]: string } {
    return {
      identificationResult: 'identification_result',
      identificationMessage: 'identification_message',
      identificationCode: 'identification_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      identificationResult: 'string',
      identificationMessage: 'string',
      identificationCode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 发行数据包
export class DistributeDataPackage extends $tea.Model {
  // 原始数据
  dataList: RawData[];
  // 发行设备Id
  /**
   * @example
   * 244
   */
  distributeDeviceId: string;
  // 打包时间
  packageTime: number;
  static names(): { [key: string]: string } {
    return {
      dataList: 'data_list',
      distributeDeviceId: 'distribute_device_id',
      packageTime: 'package_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataList: { 'type': 'array', 'itemType': RawData },
      distributeDeviceId: 'string',
      packageTime: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic项目品类行业场景内容
export class IotbasicCategoryIndustrySceneInfo extends $tea.Model {
  // 行业
  /**
   * @example
   * 工业
   */
  industry: string;
  // 场景
  /**
   * @example
   * 智能工业
   */
  scene: string;
  static names(): { [key: string]: string } {
    return {
      industry: 'industry',
      scene: 'scene',
    };
  }

  static types(): { [key: string]: any } {
    return {
      industry: 'string',
      scene: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic设备模型固定属性
export class IotbasicDeviceModelFixedAttributeInfo extends $tea.Model {
  // 属性说明
  /**
   * @example
   * name
   */
  attributeName: string;
  // 属性名称
  /**
   * @example
   * value
   */
  attributeValue: string;
  // 数据值类型
  // 字符串：string
  // 数字：long
  /**
   * @example
   * string
   */
  dataType: string;
  // dataType为string时，表示数据长度最小值
  // dataType为long时，表示数据范围最小值
  dataRangeMin: number;
  // dataType为string时，表示数据长度最大值
  // dataType为long时，表示数据范围最大值
  dataRangeMax: number;
  static names(): { [key: string]: string } {
    return {
      attributeName: 'attribute_name',
      attributeValue: 'attribute_value',
      dataType: 'data_type',
      dataRangeMin: 'data_range_min',
      dataRangeMax: 'data_range_max',
    };
  }

  static types(): { [key: string]: any } {
    return {
      attributeName: 'string',
      attributeValue: 'string',
      dataType: 'string',
      dataRangeMin: 'number',
      dataRangeMax: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 批量定时控车 批次详情
export class BatchJobDetail extends $tea.Model {
  // 批次Id
  /**
   * @example
   * ""
   */
  batchId?: string;
  // 批次名称
  /**
   * @example
   * ""
   */
  batchName?: string;
  // 批次状态
  /**
   * @example
   * ""
   */
  status?: string;
  // 租户Id
  /**
   * @example
   * ""
   */
  tenantId?: number;
  // 触发模式
  /**
   * @example
   * ""
   */
  triggerMode?: string;
  // 定时执行时间戳
  /**
   * @example
   * 1765794345159
   */
  scheduledTime?: number;
  // 实际开始时间戳
  /**
   * @example
   * 1765794345159
   */
  actualStartTime?: number;
  // 实际结束时间戳
  /**
   * @example
   * 1765794345159
   */
  actualEndTime?: number;
  // 总设备数
  /**
   * @example
   * 1
   */
  totalCount?: number;
  // 成功数
  /**
   * @example
   * 1
   */
  successCount?: number;
  // 失败数
  /**
   * @example
   * 1
   */
  failedCount?: number;
  // 操作人
  /**
   * @example
   * ""
   */
  operator?: string;
  static names(): { [key: string]: string } {
    return {
      batchId: 'batch_id',
      batchName: 'batch_name',
      status: 'status',
      tenantId: 'tenant_id',
      triggerMode: 'trigger_mode',
      scheduledTime: 'scheduled_time',
      actualStartTime: 'actual_start_time',
      actualEndTime: 'actual_end_time',
      totalCount: 'total_count',
      successCount: 'success_count',
      failedCount: 'failed_count',
      operator: 'operator',
    };
  }

  static types(): { [key: string]: any } {
    return {
      batchId: 'string',
      batchName: 'string',
      status: 'string',
      tenantId: 'number',
      triggerMode: 'string',
      scheduledTime: 'number',
      actualStartTime: 'number',
      actualEndTime: 'number',
      totalCount: 'number',
      successCount: 'number',
      failedCount: 'number',
      operator: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 统一物联OTA固件信息响应
export class IotxOTAFirmwareResponse extends $tea.Model {
  // 主键id
  /**
   * @example
   * 632909854293495808
   */
  id?: string;
  // 创建时间
  /**
   * @example
   * 1783934538000
   */
  gmtCreate?: string;
  // 更新时间
  /**
   * @example
   * 1783934538000
   */
  gmtModified?: string;
  // 租户id
  /**
   * @example
   * POPVPRVV
   */
  tenantId?: string;
  // 可信物联唯一产品标识
  /**
   * @example
   * FuPsO4bwFbyLSrQIiL
   */
  trustProductKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // 固件包id
  /**
   * @example
   * kzDuv4OzIInE0VH5z2x5030100
   */
  firmwareId?: string;
  // OTA升级包名称
  /**
   * @example
   * OTA升级包名称
   */
  firmwareName?: string;
  // 固件包URL
  /**
   * @example
   * two_wheel_car/ota/GdzHGreIr4yBhJYHEg/jf_V1.0.65_hws-26-04-23_636999bb.bin
   */
  firmwareUrl?: string;
  // 当前OTA升级包版本号
  /**
   * @example
   * 1.0.0
   */
  destVersion?: string;
  // OTA升级包内容的签名值
  /**
   * @example
   * -
   */
  firmwareSign?: string;
  // 升级包签名方法
  /**
   * @example
   * MD5
   */
  signMethod?: string;
  // OTA升级包描述信息
  /**
   * @example
   * OTA升级包描述信息
   */
  firmwareDesc?: string;
  // 升级包文件大小
  /**
   * @example
   * 2204591
   */
  firmwareSize?: number;
  // 升级包类型  0：整包升级包, 1: 差分升级包
  /**
   * @example
   * 0
   */
  firmwareType?: number;
  // 待升级OTA模块版本号
  /**
   * @example
   * 1.0.0
   */
  srcVersion?: string;
  // OTA模块名称
  /**
   * @example
   * CAT1_OTA
   */
  moduleName?: string;
  // 是否需要在创建批量升级任务前通过升级包验证：0-不需要；1-需要
  /**
   * @example
   * 0
   */
  needToVerify?: number;
  // 推送给设备的自定义信息
  /**
   * @example
   * 推送给设备的自定义信息
   */
  udi?: string;
  // 升级包验证状态：0-未验证、1-已验证
  /**
   * @example
   * 1
   */
  verifyStatus?: number;
  // 发布状态：0-未发布、1-已发布
  /**
   * @example
   * 1
   */
  publishStatus?: number;
  // 固件包支持通道列表
  /**
   * @example
   * undefined
   */
  supportChannels?: string[];
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      tenantId: 'tenant_id',
      trustProductKey: 'trust_product_key',
      productName: 'product_name',
      firmwareId: 'firmware_id',
      firmwareName: 'firmware_name',
      firmwareUrl: 'firmware_url',
      destVersion: 'dest_version',
      firmwareSign: 'firmware_sign',
      signMethod: 'sign_method',
      firmwareDesc: 'firmware_desc',
      firmwareSize: 'firmware_size',
      firmwareType: 'firmware_type',
      srcVersion: 'src_version',
      moduleName: 'module_name',
      needToVerify: 'need_to_verify',
      udi: 'udi',
      verifyStatus: 'verify_status',
      publishStatus: 'publish_status',
      supportChannels: 'support_channels',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'string',
      gmtCreate: 'string',
      gmtModified: 'string',
      tenantId: 'string',
      trustProductKey: 'string',
      productName: 'string',
      firmwareId: 'string',
      firmwareName: 'string',
      firmwareUrl: 'string',
      destVersion: 'string',
      firmwareSign: 'string',
      signMethod: 'string',
      firmwareDesc: 'string',
      firmwareSize: 'number',
      firmwareType: 'number',
      srcVersion: 'string',
      moduleName: 'string',
      needToVerify: 'number',
      udi: 'string',
      verifyStatus: 'number',
      publishStatus: 'number',
      supportChannels: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 溯源防伪码质检请求的请求数据
export class BaiQrcodeVerifyReqData extends $tea.Model {
  // 二维码图片url
  /**
   * @example
   * http://xxxxxx
   */
  queryImageUrl: string;
  static names(): { [key: string]: string } {
    return {
      queryImageUrl: 'query_image_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      queryImageUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 线下场设备元素
export class XrVerificationModelVo extends $tea.Model {
  // 核销资源生成的实例，xr设备对应设备did
  /**
   * @example
   * qsdfskjes
   */
  instanceId: string;
  // 生成的实例名称，xr设备就的对应的具体设备sn
  /**
   * @example
   * 设备sn
   */
  instanceName: string;
  // 线下场有效期
  /**
   * @example
   * 2022-10-02 09:10:09
   */
  validTime: string;
  // 服务状态：INIT初始化、SERVICING服务中、PAUSED已暂停、EXPIRED停用
  /**
   * @example
   * INIT
   */
  seviceStatus: string;
  // 设备状态：INIT 初始化、ONLINE 在线、OFFLINE 离线、FAULT 故障、ACTIVATED 激活
  /**
   * @example
   * ONLINE
   */
  deviceStatus: string;
  // 唯一ID，对应线下场code
  /**
   * @example
   * 唯一ID，对应线下场code
   */
  resourceId: string;
  // 对应线下场名称
  /**
   * @example
   * 对应线下场名称
   */
  resourceName: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  type: string;
  static names(): { [key: string]: string } {
    return {
      instanceId: 'instance_id',
      instanceName: 'instance_name',
      validTime: 'valid_time',
      seviceStatus: 'sevice_status',
      deviceStatus: 'device_status',
      resourceId: 'resource_id',
      resourceName: 'resource_name',
      type: 'type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      instanceId: 'string',
      instanceName: 'string',
      validTime: 'string',
      seviceStatus: 'string',
      deviceStatus: 'string',
      resourceId: 'string',
      resourceName: 'string',
      type: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 智能问数据返回
export class AskdataJobResult extends $tea.Model {
  // 任务ID
  /**
   * @example
   * 97F385D2D8595AA4DC262C72965507
   */
  jobId: string;
  // 唯一标识
  /**
   * @example
   * 97F385D2D8595AA4DC262C72965507
   */
  requestId: string;
  static names(): { [key: string]: string } {
    return {
      jobId: 'job_id',
      requestId: 'request_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      jobId: 'string',
      requestId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 实体身份注册请求结构体
export class ThingsDidRegisterReq extends $tea.Model {
  // 业务编码，暂时保留，不需传入
  /**
   * @example
   * null
   */
  bizType?: string;
  // 信物链实体的所有者的分布式身份
  /**
   * @example
   * "did:mychain:xxxxx"
   */
  ownerTenantDid?: string;
  // 信物链实体附加信息 不同实体身份，有不同的json组织格式...
  // 参考
  // DeviceRegisterReqModel，
  // SpaceRegisterReqModel，
  // CorporateReqModel，
  // WarehouseReqModel，
  // 
  /**
   * @example
   * "附加信息"
   */
  thingExtraParams?: string;
  // 原始id，租户内同一类型实体唯一
  /**
   * @example
   * "租户下唯一ID"
   */
  thingOriginId: string;
  // 实体原始名称
  /**
   * @example
   * "摄像头a"
   */
  thingOriginName: string;
  // 信物链实体身份 
  // DID_TYPE_DEVICE_ALIYUN(0): 阿里云设备 
  // DID_TYPE_DEVICE_PEGASUS(1): 链机设备 
  // DID_TYPE_DEVICE_MCU(2): MCU设备 
  // DID_TYPE_DEVICE_INTEL(3): intel设备 
  // DID_TYPE_DEVICE_DEVICE(16384): 默认设备 ... 
  // DID_TYPE_CORPORATE(65536): 组织实体 
  // DID_TYPE_WAREHOUSE(131072)：仓库实体 
  // DID_TYPE_SPACE(196608)： 空间实体
  /**
   * @example
   * 0
   */
  thingType: number;
  // 实体版本
  /**
   * @example
   * "1.0.0"
   */
  thingVersion: string;
  // 信物链实体的使用方的分布式身份列表
  /**
   * @example
   * ["did:mychain:xxxx1","did:mychain:xxxx2"]
   */
  userDid?: string[];
  static names(): { [key: string]: string } {
    return {
      bizType: 'biz_type',
      ownerTenantDid: 'owner_tenant_did',
      thingExtraParams: 'thing_extra_params',
      thingOriginId: 'thing_origin_id',
      thingOriginName: 'thing_origin_name',
      thingType: 'thing_type',
      thingVersion: 'thing_version',
      userDid: 'user_did',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizType: 'string',
      ownerTenantDid: 'string',
      thingExtraParams: 'string',
      thingOriginId: 'string',
      thingOriginName: 'string',
      thingType: 'number',
      thingVersion: 'string',
      userDid: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 统一物联OTA升级任务响应
export class IotxOTATaskResponse extends $tea.Model {
  // 任务ID
  /**
   * @example
   * 785c56486ff14f72aa53c0aff20b1760
   */
  taskId?: string;
  // 设备名称
  /**
   * @example
   * FF9999995FF10202603252F71EC54393
   */
  deviceName?: string;
  // OTA批次ID
  /**
   * @example
   * cef4fc962ee7456985d011d30d3f448f
   */
  jobId?: string;
  // 固件ID
  /**
   * @example
   * 84a1f449422946d2a4e87c1c23503f6b
   */
  firmwareId?: string;
  // 可信物联唯一产品标识
  /**
   * @example
   * A7njznJkBrCCDdeIKl
   */
  trustProductKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // 源版本
  /**
   * @example
   * -
   */
  srcVersion?: string;
  // 目标版本
  /**
   * @example
   * 1.0.0
   */
  destVersion?: string;
  // 任务状态：CONFIRM, QUEUED, NOTIFIED, IN_PROGRESS, SUCCEEDED, FAILED, CANCELED
  /**
   * @example
   * CONFIRM
   */
  taskStatus?: string;
  // 升级进度
  /**
   * @example
   * 10
   */
  progress?: string;
  // 任务描述
  /**
   * @example
   * 任务描述
   */
  taskDesc?: string;
  // 超时时间
  /**
   * @example
   * 10
   */
  timeout?: string;
  // 创建时间
  /**
   * @example
   * 1783948258774
   */
  utcCreate?: string;
  // 修改时间
  /**
   * @example
   * 1783948258774
   */
  utcModified?: string;
  // 任务当前有效状态；历史任务统一为已失效；
  /**
   * @example
   * PERMANENT_CANCELED
   */
  effectiveStatus?: string;
  // 与任务当前有效状态对应的展示描述；历史成功任务不返回描述。
  /**
   * @example
   * 与任务当前有效状态对应的展示描述；历史成功任务不返回描述。
   */
  effectiveTaskDesc?: string;
  static names(): { [key: string]: string } {
    return {
      taskId: 'task_id',
      deviceName: 'device_name',
      jobId: 'job_id',
      firmwareId: 'firmware_id',
      trustProductKey: 'trust_product_key',
      productName: 'product_name',
      srcVersion: 'src_version',
      destVersion: 'dest_version',
      taskStatus: 'task_status',
      progress: 'progress',
      taskDesc: 'task_desc',
      timeout: 'timeout',
      utcCreate: 'utc_create',
      utcModified: 'utc_modified',
      effectiveStatus: 'effective_status',
      effectiveTaskDesc: 'effective_task_desc',
    };
  }

  static types(): { [key: string]: any } {
    return {
      taskId: 'string',
      deviceName: 'string',
      jobId: 'string',
      firmwareId: 'string',
      trustProductKey: 'string',
      productName: 'string',
      srcVersion: 'string',
      destVersion: 'string',
      taskStatus: 'string',
      progress: 'string',
      taskDesc: 'string',
      timeout: 'string',
      utcCreate: 'string',
      utcModified: 'string',
      effectiveStatus: 'string',
      effectiveTaskDesc: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 数据上链失败结果
export class DeviceCollectFail extends $tea.Model {
  // 上链数据采集ID
  /**
   * @example
   * 81htq898
   */
  collectId: string;
  // 错误码
  /**
   * @example
   * bad_param
   */
  code: string;
  // 错误信息
  /**
   * @example
   * 参数错误
   */
  message: string;
  static names(): { [key: string]: string } {
    return {
      collectId: 'collect_id',
      code: 'code',
      message: 'message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      collectId: 'string',
      code: 'string',
      message: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotx行程统计
export class TripStatistics extends $tea.Model {
  // 总里程
  /**
   * @example
   * 23
   */
  totalMileage: string;
  // 时间体
  /**
   * @example
   * "totalDuration":{ "value":"79", "unit":"h" }
   */
  totalDuration: TripDuration;
  // 总次数
  /**
   * @example
   * 12
   */
  totalCount: number;
  // 时期码
  /**
   * @example
   * 2
   */
  periodCode: number;
  static names(): { [key: string]: string } {
    return {
      totalMileage: 'total_mileage',
      totalDuration: 'total_duration',
      totalCount: 'total_count',
      periodCode: 'period_code',
    };
  }

  static types(): { [key: string]: any } {
    return {
      totalMileage: 'string',
      totalDuration: TripDuration,
      totalCount: 'number',
      periodCode: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 预览文件信息
export class PreviewFileInfo extends $tea.Model {
  name: string;
  type: string;
  url: string;
  expireAt: number;
  id: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      type: 'type',
      url: 'url',
      expireAt: 'expire_at',
      id: 'id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      type: 'string',
      url: 'string',
      expireAt: 'number',
      id: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 事件数据领域参数 
export class EventSpecs extends $tea.Model {
  // 物模型事件ID
  /**
   * @example
   * 7084744398341955584
   */
  eventModelId: string;
  // 是否返回上链HASH，缺省值按false处理
  /**
   * @example
   * true, false
   */
  returnHash?: boolean;
  // 业务数据标识
  /**
   * @example
   * ORDER
   */
  bizType?: string;
  // 提交日期
  /**
   * @example
   * 2024-08-15
   */
  submitDate?: string;
  // 是否是补数据内容
  /**
   * @example
   * true, false
   */
  isRepaired?: boolean;
  static names(): { [key: string]: string } {
    return {
      eventModelId: 'event_model_id',
      returnHash: 'return_hash',
      bizType: 'biz_type',
      submitDate: 'submit_date',
      isRepaired: 'is_repaired',
    };
  }

  static types(): { [key: string]: any } {
    return {
      eventModelId: 'string',
      returnHash: 'boolean',
      bizType: 'string',
      submitDate: 'string',
      isRepaired: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 数据校验失败分页查询结果
export class DataVerifyFailureDataPageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  // 
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: DataVerifyFailureData[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': DataVerifyFailureData },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 通过设备注册发行时的设备参数 （与RegByDeviceIdParam的区别在于设备端有无植入蚂蚁SDK或模组）
// 
export class RegByDeviceParm extends $tea.Model {
  // 一般是业务上唯一的设备ID/资产编码
  // 
  /**
   * @example
   * 1122
   */
  deviceId: string;
  // 数据模型ID
  /**
   * @example
   * 7033986596836630528
   */
  deviceDataModelId?: string;
  // 设备端经过蚂蚁SDK或模组初始化得到的注册信息
  /**
   * @example
   * 73546f6b656e323031323131313332393235303230303033
   */
  deviceRegContent: string;
  // 蚂蚁侧SDK或模组对device_reg_content的签名
  /**
   * @example
   * a573546f6b656e323031323131313332393235303230303033
   */
  deviceRegSignature: string;
  // sdk版本号，由蚂蚁侧提供
  /**
   * @example
   * ma1-t1-0.1.1-00.04.54
   */
  sdkId: string;
  // 设备类型编码，联系蚂蚁侧获取设备类型编码
  // 
  /**
   * @example
   * 1001
   */
  deviceTypeCode: number;
  // 设备单价 单位：分
  // 
  /**
   * @example
   * 1000
   */
  initialPrice?: number;
  // 出厂时间
  // 
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  factoryTime?: string;
  // 投放时间
  // 
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  releaseTime?: string;
  // 额外信息，联系蚂蚁侧获取参数格式
  // 
  /**
   * @example
   * {...} 
   */
  extraInfo?: string;
  // 资产所有人标识（统一社会信用代码）
  // 
  /**
   * @example
   * 91310101MA1FPCXA3G
   */
  owner?: string;
  // 资产所有人名称
  /**
   * @example
   * 蚂蚁区块链科技（上海）有限公司 
   */
  ownerName?: string;
  // 设备名称/型号
  /**
   * @example
   * 64.0V30AH
   */
  deviceName?: string;
  // 设备IMEI
  /**
   * @example
   * 823456712312345
   */
  deviceImei?: string;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      deviceDataModelId: 'device_data_model_id',
      deviceRegContent: 'device_reg_content',
      deviceRegSignature: 'device_reg_signature',
      sdkId: 'sdk_id',
      deviceTypeCode: 'device_type_code',
      initialPrice: 'initial_price',
      factoryTime: 'factory_time',
      releaseTime: 'release_time',
      extraInfo: 'extra_info',
      owner: 'owner',
      ownerName: 'owner_name',
      deviceName: 'device_name',
      deviceImei: 'device_imei',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      deviceDataModelId: 'string',
      deviceRegContent: 'string',
      deviceRegSignature: 'string',
      sdkId: 'string',
      deviceTypeCode: 'number',
      initialPrice: 'number',
      factoryTime: 'string',
      releaseTime: 'string',
      extraInfo: 'string',
      owner: 'string',
      ownerName: 'string',
      deviceName: 'string',
      deviceImei: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// xr通行证券池分页返回
export class XrTicketPoolItem extends $tea.Model {
  // 业务类型
  /**
   * @example
   * XR_LEASE
   */
  bizScene?: string;
  // 通行证名称
  /**
   * @example
   * 通行证名称
   */
  xrTicketPoolName?: string;
  // 资源id
  /**
   * @example
   * 1
   */
  resourceId?: string;
  // 有效期
  /**
   * @example
   * 2022-10-02
   */
  validTime?: string;
  // 体验时长
  /**
   * @example
   * 15(单位分钟)
   */
  testTime?: number;
  // 通行证状态：EXPIRED：已过期  VALID：有效  SALED：已出售
  /**
   * @example
   * 通行证状态
   */
  status?: string;
  // 判断已发放数量>0(USED：已使用)  判断已发放数量=0(NOT_USED：未使用)
  /**
   * @example
   * USED
   */
  useStatus?: string;
  // 资源名称
  /**
   * @example
   * 资源名称
   */
  resourceName?: string;
  // 设备集合
  /**
   * @example
   * json 或数组
   */
  xrApps?: string;
  // 券池最大票数
  /**
   * @example
   * 133
   */
  maxPoolCount?: number;
  // 租户id
  /**
   * @example
   * ADSAERDS
   */
  tenantId?: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType?: string;
  // 剩余可用券数量
  /**
   * @example
   * 100
   */
  surplusCount?: number;
  // 已发放数量 （总数-剩余数量）
  /**
   * @example
   * 12
   */
  issuedCount?: number;
  static names(): { [key: string]: string } {
    return {
      bizScene: 'biz_scene',
      xrTicketPoolName: 'xr_ticket_pool_name',
      resourceId: 'resource_id',
      validTime: 'valid_time',
      testTime: 'test_time',
      status: 'status',
      useStatus: 'use_status',
      resourceName: 'resource_name',
      xrApps: 'xr_apps',
      maxPoolCount: 'max_pool_count',
      tenantId: 'tenant_id',
      xrVerificationType: 'xr_verification_type',
      surplusCount: 'surplus_count',
      issuedCount: 'issued_count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizScene: 'string',
      xrTicketPoolName: 'string',
      resourceId: 'string',
      validTime: 'string',
      testTime: 'number',
      status: 'string',
      useStatus: 'string',
      resourceName: 'string',
      xrApps: 'string',
      maxPoolCount: 'number',
      tenantId: 'string',
      xrVerificationType: 'string',
      surplusCount: 'number',
      issuedCount: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 行程列表
export class TripView extends $tea.Model {
  // 开始时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  tripBeginTime: string;
  // 结束时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  tripEndTime: string;
  // 行驶公里数
  /**
   * @example
   * 22
   */
  tripTotalDistance: number;
  // 用时
  tripTime: number;
  static names(): { [key: string]: string } {
    return {
      tripBeginTime: 'trip_begin_time',
      tripEndTime: 'trip_end_time',
      tripTotalDistance: 'trip_total_distance',
      tripTime: 'trip_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tripBeginTime: 'string',
      tripEndTime: 'string',
      tripTotalDistance: 'number',
      tripTime: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// tlsnotary文件认证成功后上传到oss的文件链接列表
export class TlsnotaryUploadOssLinks extends $tea.Model {
  // 证书链摘要文件的oss链接
  /**
   * @example
   * tlsnotary/{taskId}.json
   */
  certChainDigestLink: string;
  // 邮件eml文件的oss链接
  /**
   * @example
   * tlsnotary/{taskId}.eml
   */
  emlFileLink: string;
  static names(): { [key: string]: string } {
    return {
      certChainDigestLink: 'cert_chain_digest_link',
      emlFileLink: 'eml_file_link',
    };
  }

  static types(): { [key: string]: any } {
    return {
      certChainDigestLink: 'string',
      emlFileLink: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 实体身份更新请求结构体，设备/仓库/空间/组织
export class ThingsDidUpdateReq extends $tea.Model {
  // 业务类型，默认空
  /**
   * @example
   * null
   */
  bizType?: string;
  // 待更新的实体did
  /**
   * @example
   * "did:iot:xxxxx"
   */
  thingDid: string;
  // 更新内容，参考更新请求不同实体类型结构体，对应不同实体类型不一样
  // 信物链实体附加信息 不同实体身份，有不同的json组织格式，
  // 参考 DeviceRegisterReqModel， SpaceRegisterReqModel， CorporateReqModel， WarehouseReqModel，
  /**
   * @example
   * 参考结构体
   */
  thingExtraParams?: string;
  // 更新后的实体版本
  /**
   * @example
   * "1.0.1"
   */
  thingVersion: string;
  static names(): { [key: string]: string } {
    return {
      bizType: 'biz_type',
      thingDid: 'thing_did',
      thingExtraParams: 'thing_extra_params',
      thingVersion: 'thing_version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizType: 'string',
      thingDid: 'string',
      thingExtraParams: 'string',
      thingVersion: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic数控设备信息
export class IotbasicDigitalKeyDeviceInfo extends $tea.Model {
  // 设备id
  /**
   * @example
   * 125839
   */
  devid: string;
  // 设备名称
  /**
   * @example
   * 867186033894659
   */
  devName: string;
  // 设备sn
  /**
   * @example
   * 9726001010008SC30N96
   */
  sn: string;
  // Ccid
  /**
   * @example
   * 898602B1191870002179
   */
  ccid: string;
  // Msisdn
  /**
   * @example
   * 1064818313682
   */
  msisdn: string;
  // tbox固件版本号(16进制)
  /**
   * @example
   * 80000109
   */
  ver: string;
  static names(): { [key: string]: string } {
    return {
      devid: 'devid',
      devName: 'dev_name',
      sn: 'sn',
      ccid: 'ccid',
      msisdn: 'msisdn',
      ver: 'ver',
    };
  }

  static types(): { [key: string]: any } {
    return {
      devid: 'string',
      devName: 'string',
      sn: 'string',
      ccid: 'string',
      msisdn: 'string',
      ver: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二维码识别请求
export class BaiQrcodeParseReqData extends $tea.Model {
  // 待识别图片的url
  /**
   * @example
   * http://testImage.com/xxxxx
   */
  imageUrl: string;
  static names(): { [key: string]: string } {
    return {
      imageUrl: 'image_url',
    };
  }

  static types(): { [key: string]: any } {
    return {
      imageUrl: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 部标设备信息
export class JtDevice extends $tea.Model {
  // 设备ID
  /**
   * @example
   * STRING 123ABC
   */
  deviceId: string;
  // 场景码
  /**
   * @example
   * 123ABC
   */
  scene: string;
  // 可信设备ID
  /**
   * @example
   * 7006071575276187649
   */
  trustiotDeviceId: number;
  // 设备注册时间
  /**
   * @example
   * 1686497064968
   */
  gmtCreate: number;
  // 设备是否在线
  /**
   * @example
   * true, false
   */
  online: boolean;
  // 设备型号
  /**
   * @example
   * 丰图T8
   */
  deviceModel?: string;
  // 终端型号
  /**
   * @example
   * 型号A
   */
  terminalType?: string;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      scene: 'scene',
      trustiotDeviceId: 'trustiot_device_id',
      gmtCreate: 'gmt_create',
      online: 'online',
      deviceModel: 'device_model',
      terminalType: 'terminal_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      scene: 'string',
      trustiotDeviceId: 'number',
      gmtCreate: 'number',
      online: 'boolean',
      deviceModel: 'string',
      terminalType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic ota模块信息
export class IotbasicOtaModuleInfo extends $tea.Model {
  // OTA模块名称
  /**
   * @example
   * barcodeScanner
   */
  moduleName: string;
  // 最新版本号
  /**
   * @example
   * 1.1.1
   */
  lastVersion?: string;
  static names(): { [key: string]: string } {
    return {
      moduleName: 'module_name',
      lastVersion: 'last_version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      moduleName: 'string',
      lastVersion: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链存证查询请求结构体
export class EvidenceQueryInfoReq extends $tea.Model {
  // 暂时保留
  /**
   * @example
   * null
   */
  deviceSignature?: string;
  // 暂时保留
  /**
   * @example
   * null
   */
  deviceUid?: string;
  // 不同上链方式
  // "CZ": 普通存证
  // "IOTPAY": 支付存证
  // "RAW": 文本上链
  // "TTTS": 溯源存证
  /**
   * @example
   * "CZ"
   */
  queryType: string;
  // 查询的链上交易txHash
  /**
   * @example
   * "516e981c8b62c6ef08dc99b5f5165ab2a8592b5a116298788f95bbd45d0cc499"
   */
  txHash: string;
  static names(): { [key: string]: string } {
    return {
      deviceSignature: 'device_signature',
      deviceUid: 'device_uid',
      queryType: 'query_type',
      txHash: 'tx_hash',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceSignature: 'string',
      deviceUid: 'string',
      queryType: 'string',
      txHash: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 未完成升级任务展示对象
export class UnfinishedUpgradeTaskVO extends $tea.Model {
  // OTA 任务所属通道：TUYA_4G / EKYT_BLE / IOT_AGENT_BLE
  /**
   * @example
   * TUYA_4G
   */
  channel?: string;
  // OTA 任务 ID
  /**
   * @example
   * fc5068e629284b3a8c4424b109583705
   */
  taskId?: string;
  // 任务对应的设备展示标识
  /**
   * @example
   * undefined
   */
  deviceIdentity?: DeviceIdentity;
  // 任务对应的 OTA 模块定位信息
  /**
   * @example
   * undefined
   */
  moduleLocator?: ModuleLocator;
  // 任务源版本号
  /**
   * @example
   * 1.0.0
   */
  srcVersion?: string;
  // 任务目标版本号
  /**
   * @example
   * 1.0.0
   */
  destVersion?: string;
  // 设备当前模块版本号
  /**
   * @example
   * 1.0.0
   */
  curVersion?: string;
  // 固件包 ID
  /**
   * @example
   * 25c3f69752244678a84f663e4d48a56a
   */
  firmwareId?: string;
  // OTA 批次 ID
  /**
   * @example
   * 3a1fd361e7984e15afca3450d9b0df8b
   */
  jobId?: string;
  // 升级提示文案
  /**
   * @example
   * 升级提示文案
   */
  upgradeDesc?: string;
  // 升级模式：CHECK -检测升级 / REMIND - 提醒升级/ FORCE - 强制升级
  /**
   * @example
   * CHECK
   */
  upgradeMode?: string;
  // 任务状态：CONFIRM / QUEUED / NOTIFIED / IN_PROGRESS / FAILED / CANCELED 等
  /**
   * @example
   * CONFIRM
   */
  taskStatus?: string;
  // 任务创建时间
  /**
   * @example
   * 1782973123964
   */
  utcCreate?: string;
  // 任务最后更新时间
  /**
   * @example
   * 1782973123964
   */
  utcModified?: string;
  static names(): { [key: string]: string } {
    return {
      channel: 'channel',
      taskId: 'task_id',
      deviceIdentity: 'device_identity',
      moduleLocator: 'module_locator',
      srcVersion: 'src_version',
      destVersion: 'dest_version',
      curVersion: 'cur_version',
      firmwareId: 'firmware_id',
      jobId: 'job_id',
      upgradeDesc: 'upgrade_desc',
      upgradeMode: 'upgrade_mode',
      taskStatus: 'task_status',
      utcCreate: 'utc_create',
      utcModified: 'utc_modified',
    };
  }

  static types(): { [key: string]: any } {
    return {
      channel: 'string',
      taskId: 'string',
      deviceIdentity: DeviceIdentity,
      moduleLocator: ModuleLocator,
      srcVersion: 'string',
      destVersion: 'string',
      curVersion: 'string',
      firmwareId: 'string',
      jobId: 'string',
      upgradeDesc: 'string',
      upgradeMode: 'string',
      taskStatus: 'string',
      utcCreate: 'string',
      utcModified: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二轮车操作日志分页查询结果
export class EBikeOperationLogPageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: EBikeOperationLog[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': EBikeOperationLog },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic设备升级列表信息
export class IotbasicReleaseDeviceInfo extends $tea.Model {
  // 应用名称
  /**
   * @example
   * 应用名称
   */
  apkName: string;
  // 应用版本号
  /**
   * @example
   * apkVersion
   */
  apkVersion: string;
  // 工单id
  /**
   * @example
   * orderId
   */
  orderId: string;
  // 工单名称
  /**
   * @example
   * orderName
   */
  orderName: string;
  // 任务id
  /**
   * @example
   * taskId
   */
  taskId: string;
  // 设备升级任务唯一id
  /**
   * @example
   * orderDetailId
   */
  orderDetailId: string;
  // 设备sn
  /**
   * @example
   * deviceSn
   */
  deviceSn: string;
  // 设备id
  /**
   * @example
   * deviceId
   */
  deviceId: string;
  // 设备升级状态
  // 待确认：CONFIRM
  // 待推送：QUEUED
  // 已推送：NOTIFIED
  // 升级中：IN_PROGRESS
  // 升级成功：SUCCEEDED
  // 升级失败：FAILED
  // 已取消：CANCELED
  // 升级超时：TIMEOUT
  /**
   * @example
   * QUEUED
   */
  status: string;
  // 发布时间
  /**
   * @example
   * 2024-06-06 11:11:11
   */
  releaseTime?: string;
  // 升级完成时间
  /**
   * @example
   * 2024-06-06 11:11:11
   */
  upgradeTime?: string;
  static names(): { [key: string]: string } {
    return {
      apkName: 'apk_name',
      apkVersion: 'apk_version',
      orderId: 'order_id',
      orderName: 'order_name',
      taskId: 'task_id',
      orderDetailId: 'order_detail_id',
      deviceSn: 'device_sn',
      deviceId: 'device_id',
      status: 'status',
      releaseTime: 'release_time',
      upgradeTime: 'upgrade_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      apkName: 'string',
      apkVersion: 'string',
      orderId: 'string',
      orderName: 'string',
      taskId: 'string',
      orderDetailId: 'string',
      deviceSn: 'string',
      deviceId: 'string',
      status: 'string',
      releaseTime: 'string',
      upgradeTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备批次重置状态查询
export class AiDeviceBatchResetStatusQuery extends $tea.Model {
  // 设备Id
  /**
   * @example
   * 11223344556778899
   */
  deviceId: string;
  // 重置id
  /**
   * @example
   * 重置id
   */
  resetId: string;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      resetId: 'reset_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      resetId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备硬件模块信息体
export class IotBasicDeviceHardWareModule extends $tea.Model {
  // 所属规格
  /**
   * @example
   * 12321321
   */
  specsId: number;
  // 硬件模块ID
  /**
   * @example
   * 12321321
   */
  hardwareModuleId: number;
  // 模块名称
  /**
   * @example
   * 反扫头
   */
  hardwareModuleName: string;
  // 模块编码
  /**
   * @example
   * REVERSE_SCANNING_HEAD
   */
  hardwareModuleValue: string;
  // 模块参数
  /**
   * @example
   * {"size":102}
   */
  hardwareModuleParam: string;
  static names(): { [key: string]: string } {
    return {
      specsId: 'specs_id',
      hardwareModuleId: 'hardware_module_id',
      hardwareModuleName: 'hardware_module_name',
      hardwareModuleValue: 'hardware_module_value',
      hardwareModuleParam: 'hardware_module_param',
    };
  }

  static types(): { [key: string]: any } {
    return {
      specsId: 'number',
      hardwareModuleId: 'number',
      hardwareModuleName: 'string',
      hardwareModuleValue: 'string',
      hardwareModuleParam: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 行程统计概览
export class TripStatisticsView extends $tea.Model {
  // 过去七天内所有行驶记录的总里程	，单位km
  /**
   * @example
   * 20km
   */
  totalDistance: string;
  // 行驶总用时
  /**
   * @example
   * 3
   */
  totalDuration: string;
  // 骑行次数
  /**
   * @example
   * 2
   */
  tripCount: string;
  // 最近一次行驶的里程
  /**
   * @example
   * 2
   */
  lastTripDistance: string;
  // 最近一次行驶的平均速度	，单位  km/h
  /**
   * @example
   * 45
   */
  lastTripAvgSpeed: string;
  // 最近一次行驶的最大速度	
  /**
   * @example
   * 50
   */
  lastTripMaxSpeed: string;
  // 最后一次行驶用时
  /**
   * @example
   * 8
   */
  lastTripSpendTime: string;
  static names(): { [key: string]: string } {
    return {
      totalDistance: 'total_distance',
      totalDuration: 'total_duration',
      tripCount: 'trip_count',
      lastTripDistance: 'last_trip_distance',
      lastTripAvgSpeed: 'last_trip_avg_speed',
      lastTripMaxSpeed: 'last_trip_max_speed',
      lastTripSpendTime: 'last_trip_spend_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      totalDistance: 'string',
      totalDuration: 'string',
      tripCount: 'string',
      lastTripDistance: 'string',
      lastTripAvgSpeed: 'string',
      lastTripMaxSpeed: 'string',
      lastTripSpendTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 订单同步失败结果
export class DeviceOrderFail extends $tea.Model {
  // 订单id
  /**
   * @example
   * 90
   */
  orderId: string;
  // 设备did
  /**
   * @example
   * asdfg
   */
  deviceDid: string;
  // 返回code
  /**
   * @example
   * Fail
   */
  code: string;
  // 失败
  /**
   * @example
   * 返回信息
   */
  message: string;
  static names(): { [key: string]: string } {
    return {
      orderId: 'order_id',
      deviceDid: 'device_did',
      code: 'code',
      message: 'message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      orderId: 'string',
      deviceDid: 'string',
      code: 'string',
      message: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二维码验真接口返回值
export class BaiQrcodeComparisonRespData extends $tea.Model {
  // 识别结果（REAL：真   FAKE：假   UNABLE_IDENTIFY：无法识别）
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  // 辅助识别结果码
  /**
   * @example
   * 200
   */
  identificationCode?: string;
  // 辅助识别信息
  /**
   * @example
   * 识别成功
   */
  identificationMessage?: string;
  // 无法识别时提示的解决方案
  /**
   * @example
   * 调整焦距
   */
  unableIdentifySolution?: string;
  static names(): { [key: string]: string } {
    return {
      identificationResult: 'identification_result',
      identificationCode: 'identification_code',
      identificationMessage: 'identification_message',
      unableIdentifySolution: 'unable_identify_solution',
    };
  }

  static types(): { [key: string]: any } {
    return {
      identificationResult: 'string',
      identificationCode: 'string',
      identificationMessage: 'string',
      unableIdentifySolution: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 智能体信息
export class AgentInfo extends $tea.Model {
  // 智能体id
  /**
   * @example
   * 11223344556778899
   */
  agentId: string;
  // 智能体名字
  /**
   * @example
   * 碳矩阵智能体
   */
  agentName: string;
  // 系统提示词
  /**
   * @example
   * 你是碳矩阵智能助手
   */
  systemPrompt: string;
  // 模型提供方
  /**
   * @example
   * aliyun
   */
  modelProvider: string;
  // 模型
  /**
   * @example
   * 11223344556778899
   */
  modelId: string;
  // skills信息
  /**
   * @example
   * undefined
   */
  skills: SkillInfo[];
  // mcp信息
  /**
   * @example
   * undefined
   */
  mcps: McpInfo[];
  // 子智能体id
  /**
   * @example
   * undefined
   */
  subAgents?: string[];
  // 子智能体详情
  /**
   * @example
   * undefined
   */
  subAgentInfoList?: SubAgentInfo[];
  // 实例id
  /**
   * @example
   * 11223344556778899
   */
  instanceId: string;
  static names(): { [key: string]: string } {
    return {
      agentId: 'agent_id',
      agentName: 'agent_name',
      systemPrompt: 'system_prompt',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      skills: 'skills',
      mcps: 'mcps',
      subAgents: 'sub_agents',
      subAgentInfoList: 'sub_agent_info_list',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      agentId: 'string',
      agentName: 'string',
      systemPrompt: 'string',
      modelProvider: 'string',
      modelId: 'string',
      skills: { 'type': 'array', 'itemType': SkillInfo },
      mcps: { 'type': 'array', 'itemType': McpInfo },
      subAgents: { 'type': 'array', 'itemType': 'string' },
      subAgentInfoList: { 'type': 'array', 'itemType': SubAgentInfo },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 可信设备ID及其关联的设备ID
export class TrustiotDeviceIdMap extends $tea.Model {
  // 可信设备ID
  /**
   * @example
   * 7006413673662394390
   */
  trustiotDeviceId: number;
  // 设备ID	
  /**
   * @example
   * 1122
   */
  deviceId: string;
  // 设备注册的上链哈希
  /**
   * @example
   * ba9de337190b017ea6255bffa226ea5ed91cbb03babb42e5a35d652ca30cdce1
   */
  chainDeviceId: string;
  static names(): { [key: string]: string } {
    return {
      trustiotDeviceId: 'trustiot_device_id',
      deviceId: 'device_id',
      chainDeviceId: 'chain_device_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      trustiotDeviceId: 'number',
      deviceId: 'string',
      chainDeviceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 统一物联OTA任务查询响应
export class IotxOTAJobResponse extends $tea.Model {
  // 批次id
  /**
   * @example
   * 2c692f39bbaf43b08590d6daede5895f
   */
  jobId?: string;
  // 任务状态：PLANNED：计划中；IN_PROGRESS：执行中；COMPLETED：已完成；CANCELED：已取消；
  /**
   * @example
   * PLANNED
   */
  jobStatus?: string;
  // 任务类型：VERIFY：升级包验证批次。 STATIC_UPGRADE：批量升级批次。
  /**
   * @example
   * STATIC_UPGRADE
   */
  jobType?: string;
  // 产品唯一标识
  /**
   * @example
   * FuPsO4bwFbyLSrQIiL
   */
  trustOroductKey?: string;
  // OTA固件包ID
  /**
   * @example
   * 563785f86a6144e2838b3bd1f077f652
   */
  firmwareId?: string;
  // 升级目标版本号
  /**
   * @example
   * 1.0.0
   */
  destVersion?: string;
  // 下载协议
  /**
   * @example
   * -
   */
  downloadProtocol?: string;
  // 升级批次描述
  /**
   * @example
   * 升级批次描述
   */
  jobDesc?: string;
  // 升级策略：VERIFY、STATIC
  /**
   * @example
   * STATIC
   */
  selectionType?: string;
  // 升级范围 ALL：全量升级、SPECIFIC：定向升级
  /**
   * @example
   * ALL
   */
  targetSelection?: string;
  // 待升级版本号列表
  srcVersion?: string[];
  // 升级失败后自动重试间隔：0：立即重试、10：10分钟后重试、30：30分钟后重试、60：60分钟（即1小时）后重试、1440：1,440分钟（即24小时）后重试。不传入此参数，则表示不重试。
  /**
   * @example
   * 10
   */
  retryInterval?: number;
  // 自动重试次数：1：1次、2：2次、5：5次。如果传入RetryInterval参数，则需传入该参数
  /**
   * @example
   * 1
   */
  retryCount?: number;
  // 升级超时时间：0-1440
  /**
   * @example
   * 10
   */
  timeoutInMinutes?: number;
  // 定向升级的设备名称列表
  /**
   * @example
   * undefined
   */
  targetDeviceName?: string[];
  // 是否需App确认升级
  /**
   * @example
   * true
   */
  needConfirm?: boolean;
  // 创建时间
  /**
   * @example
   * 1783948258716
   */
  gmtCreate?: string;
  // 更新时间
  /**
   * @example
   * 1783948258716
   */
  gmtModified?: string;
  // 批次实际执行通道：TUYA_4G、EKYT_BLE
  /**
   * @example
   * TUYA_4G
   */
  channel?: string;
  // 同设备同模块覆盖策略
  /**
   * @example
   * OVERRIDE
   */
  overrideMode?: string;
  // 多模块并发策略
  /**
   * @example
   * ALLOW
   */
  multiModuleMode?: string;
  // 批次升级方式
  /**
   * @example
   * REMIND
   */
  upgradeMode?: string;
  static names(): { [key: string]: string } {
    return {
      jobId: 'job_id',
      jobStatus: 'job_status',
      jobType: 'job_type',
      trustOroductKey: 'trust_oroduct_key',
      firmwareId: 'firmware_id',
      destVersion: 'dest_version',
      downloadProtocol: 'download_protocol',
      jobDesc: 'job_desc',
      selectionType: 'selection_type',
      targetSelection: 'target_selection',
      srcVersion: 'src_version',
      retryInterval: 'retry_interval',
      retryCount: 'retry_count',
      timeoutInMinutes: 'timeout_in_minutes',
      targetDeviceName: 'target_device_name',
      needConfirm: 'need_confirm',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      channel: 'channel',
      overrideMode: 'override_mode',
      multiModuleMode: 'multi_module_mode',
      upgradeMode: 'upgrade_mode',
    };
  }

  static types(): { [key: string]: any } {
    return {
      jobId: 'string',
      jobStatus: 'string',
      jobType: 'string',
      trustOroductKey: 'string',
      firmwareId: 'string',
      destVersion: 'string',
      downloadProtocol: 'string',
      jobDesc: 'string',
      selectionType: 'string',
      targetSelection: 'string',
      srcVersion: { 'type': 'array', 'itemType': 'string' },
      retryInterval: 'number',
      retryCount: 'number',
      timeoutInMinutes: 'number',
      targetDeviceName: { 'type': 'array', 'itemType': 'string' },
      needConfirm: 'boolean',
      gmtCreate: 'string',
      gmtModified: 'string',
      channel: 'string',
      overrideMode: 'string',
      multiModuleMode: 'string',
      upgradeMode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// ProductKey分页查询结果
export class ProductKeyPageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  // 
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: ProductKeyModel[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': ProductKeyModel },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二级商户信息
export class SubMerchantParams extends $tea.Model {
  // 子商户的商户id
  /**
   * @example
   * 2088123412341234
   */
  subMerchantId: string;
  // 子商户的商户名称
  /**
   * @example
   * 滴滴出行
   */
  subMerchantName: string;
  // 子商户的服务名称
  /**
   * @example
   * 滴滴出行免密支付
   */
  subMerchantServiceName: string;
  // 子商户的服务描述
  /**
   * @example
   * 免密付车费，单次最高500
   */
  subMerchantServiceDescription: string;
  static names(): { [key: string]: string } {
    return {
      subMerchantId: 'sub_merchant_id',
      subMerchantName: 'sub_merchant_name',
      subMerchantServiceName: 'sub_merchant_service_name',
      subMerchantServiceDescription: 'sub_merchant_service_description',
    };
  }

  static types(): { [key: string]: any } {
    return {
      subMerchantId: 'string',
      subMerchantName: 'string',
      subMerchantServiceName: 'string',
      subMerchantServiceDescription: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// xr用户通行证分页结果信息
export class XrUserTicketPageInfo extends $tea.Model {
  // 用户id
  /**
   * @example
   * 2088**
   */
  userId: string;
  // 用户通行证编码
  /**
   * @example
   * 2739875205
   */
  xrTicketCode: string;
  // xr通行证资源池名称
  /**
   * @example
   * 资源池001
   */
  xrTicketPoolName: string;
  // 资源名称
  /**
   * @example
   * 资源001
   */
  resourceName: string;
  // 用户通行证状态
  /**
   * @example
   * VALID
   */
  status: string;
  // 有效期
  /**
   * @example
   * 2023-04-06
   */
  validTime: string;
  // 所属业务
  /**
   * @example
   * XR_LEASE
   */
  bizScene: string;
  // 租户id
  /**
   * @example
   * QWERTYUI
   */
  tenantId: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType: string;
  static names(): { [key: string]: string } {
    return {
      userId: 'user_id',
      xrTicketCode: 'xr_ticket_code',
      xrTicketPoolName: 'xr_ticket_pool_name',
      resourceName: 'resource_name',
      status: 'status',
      validTime: 'valid_time',
      bizScene: 'biz_scene',
      tenantId: 'tenant_id',
      xrVerificationType: 'xr_verification_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      userId: 'string',
      xrTicketCode: 'string',
      xrTicketPoolName: 'string',
      resourceName: 'string',
      status: 'string',
      validTime: 'string',
      bizScene: 'string',
      tenantId: 'string',
      xrVerificationType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 标签流转历史
export class LabelTrace extends $tea.Model {
  // 操作内容
  /**
   * @example
   * XXXXX
   */
  content?: string;
  // 链上哈希
  /**
   * @example
   * XXXXX
   */
  txHash: string;
  // 上链时间
  /**
   * @example
   * XXXXX
   */
  txTime?: string;
  // 上链失败的错误码
  /**
   * @example
   * XXXXX
   */
  errorCode?: string;
  // 上链失败的错误信息
  /**
   * @example
   * XXXXX
   */
  errorMsg?: string;
  // 是否上链成功
  /**
   * @example
   * true, false
   */
  isSuccess?: boolean;
  // 标签对应资产版本号
  /**
   * @example
   * 1
   */
  version?: number;
  static names(): { [key: string]: string } {
    return {
      content: 'content',
      txHash: 'tx_hash',
      txTime: 'tx_time',
      errorCode: 'error_code',
      errorMsg: 'error_msg',
      isSuccess: 'is_success',
      version: 'version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      content: 'string',
      txHash: 'string',
      txTime: 'string',
      errorCode: 'string',
      errorMsg: 'string',
      isSuccess: 'boolean',
      version: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 召回测试命中片段（I-0133）
export class OpenApiRecallItem extends $tea.Model {
  /**
   * @example
   * undefined
   */
  text: string;
  /**
   * @example
   * undefined
   */
  sourceFile: string;
  // 现有召回引擎原始相关性分数，不假定0到1
  /**
   * @example
   * undefined
   */
  score: number;
  static names(): { [key: string]: string } {
    return {
      text: 'text',
      sourceFile: 'source_file',
      score: 'score',
    };
  }

  static types(): { [key: string]: any } {
    return {
      text: 'string',
      sourceFile: 'string',
      score: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 证书授权信息查询结果
export class SkuGrantStockInfoResp extends $tea.Model {
  // 产品型号
  /**
   * @example
   * TEST-MODEL-0001
   */
  productModel?: string;
  // 产品形式，取值范围： SOFTWARE_HARDWARE：软硬一体（SE方案）, SOFTWARE：纯软（非SE方案）
  /**
   * @example
   * SOFTWARE_HARDWARE
   */
  productForm?: string;
  // 凭证种类列表，取值范围： ["PAYMENT"]：支付码， ["PAYMENT","TRANSIT"]：支付码+乘车码
  /**
   * @example
   * ["PAYMENT"]
   */
  features?: string[];
  // 授权数量(指当前证书凭证种类下未消耗的证书数量)
  /**
   * @example
   * 10
   */
  certNum?: number;
  static names(): { [key: string]: string } {
    return {
      productModel: 'product_model',
      productForm: 'product_form',
      features: 'features',
      certNum: 'cert_num',
    };
  }

  static types(): { [key: string]: any } {
    return {
      productModel: 'string',
      productForm: 'string',
      features: { 'type': 'array', 'itemType': 'string' },
      certNum: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic设备模型属性
export class IotbasicDeviceModelAttributeInfo extends $tea.Model {
  // 型号
  /**
   * @example
   * A2
   */
  modelValue: string;
  // 规格列表
  // 为空表示使用标准规格
  specsList?: string[];
  static names(): { [key: string]: string } {
    return {
      modelValue: 'model_value',
      specsList: 'specs_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      modelValue: 'string',
      specsList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备注册状态项（I-0133）
export class OpenApiDeviceImportStatusItem extends $tea.Model {
  // MAC输入
  /**
   * @example
   * undefined
   */
  uid: string;
  // 现有设备记录业务ID
  /**
   * @example
   * undefined
   */
  deviceId: string;
  // NOT_FOUND是查询未找到记录；其他三态原样映射AiDeviceStatusEnum；枚举:NOT_FOUND,REGISTERING,REGISTERED,REGISTER_FAILED
  /**
   * @example
   * undefined
   */
  status: string;
  // 设备绑定的智能体ID；可用于对话等后续操作；NOT_FOUND时为null
  /**
   * @example
   * undefined
   */
  agentId: string;
  // 设备别名（若已设置）；NOT_FOUND时为null
  /**
   * @example
   * undefined
   */
  alias: string;
  static names(): { [key: string]: string } {
    return {
      uid: 'uid',
      deviceId: 'device_id',
      status: 'status',
      agentId: 'agent_id',
      alias: 'alias',
    };
  }

  static types(): { [key: string]: any } {
    return {
      uid: 'string',
      deviceId: 'string',
      status: 'string',
      agentId: 'string',
      alias: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 告警策略分页查询结果
export class AlertStrategyPageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  // 
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: AlertStrategy[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': AlertStrategy },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 场景分页查询结果
export class ScenePageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  // 
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: SceneModel[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': SceneModel },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链实体查询返回的数据结构，对应数据表字段
export class DidBaseQueryResp extends $tea.Model {
  // 授权水平，0-默认关联授权
  /**
   * @example
   * 0
   */
  authLevel?: number;
  // 证书公钥，特定实体可查询
  /**
   * @example
   * ""
   */
  certPublicKey?: string;
  // 证书文本，特定实体可以查询
  /**
   * @example
   * “”
   */
  certText?: string;
  // DID扩展，设备/企业组织/仓库/空间的解析同ThingExtraParams
  /**
   * @example
   * ""
   */
  didExtension?: string;
  // did公钥，特定w3c did实体可查询
  /**
   * @example
   * ""
   */
  didPublicKey?: string;
  // DID用户名，w3c did实体可查询
  /**
   * @example
   * ""
   */
  didUsername?: string;
  // 所有者DID
  /**
   * @example
   * "did:iot:xxxxx"
   */
  ownerDid?: string;
  // 实体附属空间列表，例如仓库下属库位，设备关联库位等
  /**
   * @example
   * ["",""]
   */
  spacesAttached?: string[];
  // 实体附属实体列表，例如空间关联设备列表
  /**
   * @example
   * ["",""]
   */
  thingsAttached?: string[];
  // 实体属性，在阿里云iot设备，对应三元组
  /**
   * @example
   * ",,"
   */
  thingAttribute?: string;
  // 原始ID
  /**
   * @example
   * "原始ID"
   */
  thingId?: string;
  // 实体物模型id
  /**
   * @example
   * ""
   */
  thingModelId?: string;
  // 服务端点，可实现w3c service endpoint
  /**
   * @example
   * ""
   */
  thingServiceEndpoint?: string;
  // 设备状态需要是通过 updateStatus api更新，
  // 其他状态通过updateThingsDid api更新
  /**
   * @example
   * 实体状态
   */
  thingStatus?: string;
  // 实体类型，注册时候的类型
  // 0: 阿里云设备
  // 1: 链机设备
  // 2: MCU设备
  // 3: INTEL设备
  // 16384:  默认设备
  // 65536: 组织身份
  // 131072: 仓库身份
  // 196608: 空间身份
  /**
   * @example
   * 0
   */
  thingType?: number;
  // 实体版本
  /**
   * @example
   * "1.0.0"
   */
  thingVersion?: string;
  // 使用者DID列表
  /**
   * @example
   * ["did:iot:xxxxx","did:iot:yyyyy"]
   */
  userDidList?: string[];
  // 查询的did
  /**
   * @example
   * "did:iot:xxxx"
   */
  did?: string;
  static names(): { [key: string]: string } {
    return {
      authLevel: 'auth_level',
      certPublicKey: 'cert_public_key',
      certText: 'cert_text',
      didExtension: 'did_extension',
      didPublicKey: 'did_public_key',
      didUsername: 'did_username',
      ownerDid: 'owner_did',
      spacesAttached: 'spaces_attached',
      thingsAttached: 'things_attached',
      thingAttribute: 'thing_attribute',
      thingId: 'thing_id',
      thingModelId: 'thing_model_id',
      thingServiceEndpoint: 'thing_service_endpoint',
      thingStatus: 'thing_status',
      thingType: 'thing_type',
      thingVersion: 'thing_version',
      userDidList: 'user_did_list',
      did: 'did',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authLevel: 'number',
      certPublicKey: 'string',
      certText: 'string',
      didExtension: 'string',
      didPublicKey: 'string',
      didUsername: 'string',
      ownerDid: 'string',
      spacesAttached: { 'type': 'array', 'itemType': 'string' },
      thingsAttached: { 'type': 'array', 'itemType': 'string' },
      thingAttribute: 'string',
      thingId: 'string',
      thingModelId: 'string',
      thingServiceEndpoint: 'string',
      thingStatus: 'string',
      thingType: 'number',
      thingVersion: 'string',
      userDidList: { 'type': 'array', 'itemType': 'string' },
      did: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 要素信息
export class AssetElementInfo extends $tea.Model {
  // 项目ID
  /**
   * @example
   * 112233
   */
  projectId: string;
  // 要素ID
  /**
   * @example
   * 112233
   */
  elementId: string;
  // 要素名称
  /**
   * @example
   * 注册要素
   */
  elementName?: string;
  // 要素类型
  /**
   * @example
   * 资产要素
   */
  elementType: string;
  // 数据来源渠道， 物理要素非必填；数据要素必填；
  /**
   * @example
   * MAAS
   */
  fromType?: string;
  // 平台领域类型， 物理要素非必填；数据要素必填；
  /**
   * @example
   * COLLECT_BIZ_DATA
   */
  dataElementType?: string;
  // 属性列表， 物理要素非必填；数据要素必填；
  /**
   * @example
   * [{...},{...}]
   */
  propertyList?: string;
  // 数据上报频率
  /**
   * @example
   * {...}
   */
  frequency?: string;
  // 物理要素类型码，包含iot和资管的
  /**
   * @example
   * {"iot":[23001], "tap":[1201]}
   */
  physicsElementTypeCode: string;
  // 业务类型
  /**
   * @example
   * ORDER
   */
  bizType?: string;
  // 该要素的存储位置， index代表数据流转顺序，location为库表/logstore名称，remark备注
  /**
   * @example
   * {...}
   */
  persistentLocation?: string;
  // 要素实例信息，用于捞取最小闭环数据
  /**
   * @example
   * {"scene": "XXX", "entityId": ["XXX"], "featureId": "XXX", "startTime": "XXX", "endTime": "XXX"}
   */
  elementInstanceConfig?: string;
  // 要素实例
  /**
   * @example
   * {...}
   */
  elementInstanceInfo?: string;
  // 属性列表来源平台 1.IOT 2.DM
  /**
   * @example
   * 1
   */
  propertySourceType?: number;
  // 拉取数据字段code请求值
  /**
   * @example
   * xxx
   */
  propertySourceId?: string;
  // 要素主键字段信息
  /**
   * @example
   * identifier
   */
  primaryKeyInfo?: string;
  // 备注
  /**
   * @example
   * xxx
   */
  remark?: string;
  static names(): { [key: string]: string } {
    return {
      projectId: 'project_id',
      elementId: 'element_id',
      elementName: 'element_name',
      elementType: 'element_type',
      fromType: 'from_type',
      dataElementType: 'data_element_type',
      propertyList: 'property_list',
      frequency: 'frequency',
      physicsElementTypeCode: 'physics_element_type_code',
      bizType: 'biz_type',
      persistentLocation: 'persistent_location',
      elementInstanceConfig: 'element_instance_config',
      elementInstanceInfo: 'element_instance_info',
      propertySourceType: 'property_source_type',
      propertySourceId: 'property_source_id',
      primaryKeyInfo: 'primary_key_info',
      remark: 'remark',
    };
  }

  static types(): { [key: string]: any } {
    return {
      projectId: 'string',
      elementId: 'string',
      elementName: 'string',
      elementType: 'string',
      fromType: 'string',
      dataElementType: 'string',
      propertyList: 'string',
      frequency: 'string',
      physicsElementTypeCode: 'string',
      bizType: 'string',
      persistentLocation: 'string',
      elementInstanceConfig: 'string',
      elementInstanceInfo: 'string',
      propertySourceType: 'number',
      propertySourceId: 'string',
      primaryKeyInfo: 'string',
      remark: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 支付芯白名单条目
export class SnWhiteListItem extends $tea.Model {
  // 场景码（APPID)
  /**
   * @example
   * TEST-0001
   */
  scene: string;
  // 设备 SN
  /**
   * @example
   * 9912191
   */
  deviceId: string;
  static names(): { [key: string]: string } {
    return {
      scene: 'scene',
      deviceId: 'device_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      scene: 'string',
      deviceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 用户操作集合
export class IotBasicUserRequest extends $tea.Model {
  // 租户ID
  /**
   * @example
   * XRE2DAS
   */
  tenantId: string;
  // 金融云用户id
  /**
   * @example
   * 12321321
   */
  cloudUserId?: string;
  // 登录名
  /**
   * @example
   * test@alibaba-inc.com
   */
  loginName?: string;
  static names(): { [key: string]: string } {
    return {
      tenantId: 'tenant_id',
      cloudUserId: 'cloud_user_id',
      loginName: 'login_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenantId: 'string',
      cloudUserId: 'string',
      loginName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备业务数据
export class BizContentGroup extends $tea.Model {
  // 设备链上ID（与scene参数、可信设备ID至少有一个参数不为空）
  /**
   * @example
   * txhash123
   */
  chainDeviceId?: string;
  // 可信设备ID（与scene参数、设备链上ID至少有一个参数不为空）
  /**
   * @example
   * 7006071575519457281
   */
  trustiotDeviceId?: number;
  // 业务Id
  // 
  // 
  /**
   * @example
   * 123123
   */
  bizId: string;
  // 业务类型
  // 
  // 
  /**
   * @example
   * 123123
   */
  bizType: string;
  // 数据内容 JSON字符串
  // 
  // 
  /**
   * @example
   * {"":"",""}
   */
  content: string;
  static names(): { [key: string]: string } {
    return {
      chainDeviceId: 'chain_device_id',
      trustiotDeviceId: 'trustiot_device_id',
      bizId: 'biz_id',
      bizType: 'biz_type',
      content: 'content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      chainDeviceId: 'string',
      trustiotDeviceId: 'number',
      bizId: 'string',
      bizType: 'string',
      content: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 行程详情
export class TripTrace extends $tea.Model {
  // 定位数据
  /**
   * @example
   * 113.784416,22.747500
   */
  deviceLocation: string;
  static names(): { [key: string]: string } {
    return {
      deviceLocation: 'device_location',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceLocation: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 任务永久取消项
export class IotxOtaTaskPermanentCancelItem extends $tea.Model {
  // OTA 执行通道：TUYA_4G / EKYT_BLE / IOT_AGENT_BLE
  /**
   * @example
   * TUYA_4G
   */
  channel: string;
  // OTA 批次 ID
  /**
   * @example
   * HudGu1xGv6n69AD3bWt8020200
   */
  jobId: string;
  // OTA 任务 ID
  /**
   * @example
   * 11117c96d904415fa1570736703d3f0c
   */
  taskId: string;
  // 固件包 ID
  /**
   * @example
   * c5755816b95e4bc9b67c49a6a03eefc8
   */
  firmwareId: string;
  // OTA 模块名，用于日志和取消标记补充
  /**
   * @example
   * BLE
   */
  moduleName: string;
  static names(): { [key: string]: string } {
    return {
      channel: 'channel',
      jobId: 'job_id',
      taskId: 'task_id',
      firmwareId: 'firmware_id',
      moduleName: 'module_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      channel: 'string',
      jobId: 'string',
      taskId: 'string',
      firmwareId: 'string',
      moduleName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 查询设备交易结果对象数据
export class QueryDeviceTransactionResultData extends $tea.Model {
  // 设备所属厂商
  /**
   * @example
   * corp
   */
  corpName: string;
  // 场景码,所属项目
  /**
   * @example
   * SMART_CAR_KEY
   */
  scene: string;
  // IMEI
  /**
   * @example
   * IMEI
   */
  deviceImei?: string;
  // 设备sn
  /**
   * @example
   * 设备sn123
   */
  deviceSn: string;
  // 设备金额
  /**
   * @example
   * 1.05
   */
  price?: string;
  // 设备分布式身份did
  /**
   * @example
   * did1223
   */
  deviceDid: string;
  // 设备终端唯一ID
  /**
   * @example
   * tuid123
   */
  deviceTuid?: string;
  // 设备参数:品类+型号+规格
  /**
   * @example
   * 123
   */
  deviceSpecs: string;
  // 所属租户
  /**
   * @example
   * QWERTYUU
   */
  tenantId: string;
  // 所属账号
  /**
   * @example
   * 123
   */
  accountName: string;
  static names(): { [key: string]: string } {
    return {
      corpName: 'corp_name',
      scene: 'scene',
      deviceImei: 'device_imei',
      deviceSn: 'device_sn',
      price: 'price',
      deviceDid: 'device_did',
      deviceTuid: 'device_tuid',
      deviceSpecs: 'device_specs',
      tenantId: 'tenant_id',
      accountName: 'account_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      corpName: 'string',
      scene: 'string',
      deviceImei: 'string',
      deviceSn: 'string',
      price: 'string',
      deviceDid: 'string',
      deviceTuid: 'string',
      deviceSpecs: 'string',
      tenantId: 'string',
      accountName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品数字指纹注册用户信息
export class GoodsDigitalFingerprintUserInfo extends $tea.Model {
  // 平台注册用户id
  /**
   * @example
   * 12207
   */
  userId: string;
  // 用户角色
  /**
   * @example
   * 渠道商/平台
   */
  userRole: string;
  // 用户登录id来源
  /**
   * @example
   * 用户登录id来源
   */
  channel: string;
  // 作为平台使用方，提供对应的渠道用户id列表
  /**
   * @example
   * ["1001","1002"]
   */
  relationUserIdList?: string[];
  static names(): { [key: string]: string } {
    return {
      userId: 'user_id',
      userRole: 'user_role',
      channel: 'channel',
      relationUserIdList: 'relation_user_id_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      userId: 'string',
      userRole: 'string',
      channel: 'string',
      relationUserIdList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 收集标签数据（元数据，无签名）
export class CollectLabelRawContent extends $tea.Model {
  // 1.设备端上报数据内容 2.与设备上报的数据一致，服务端不可修改 3.解析后需与DataModel匹配 4.映射 Label 对象结构化存储 5.转为JSON后如果是JSONObject 映射单个 Label 6.转为JSON后如果是JSONArray 映射多个 Label
  /**
   * @example
   * XXXXX
   */
  content: string;
  // 数据模型ID 
  /**
   * @example
   * 001202103171566166669
   */
  dataModelId: string;
  static names(): { [key: string]: string } {
    return {
      content: 'content',
      dataModelId: 'data_model_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      content: 'string',
      dataModelId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租户级 OTA 连续推送完整配置响应
export class ContinuousOtaConfigResponse extends $tea.Model {
  // 当前配置所属租户 ID
  /**
   * @example
   * XQBKTRQV
   */
  tenantId?: string;
  // 租户名称；跨租户管理视图中可能为空
  /**
   * @example
   * 租户名称
   */
  tenantName?: string;
  // 租户级连续推送总开关
  /**
   * @example
   * true
   */
  enabled?: boolean;
  // 同设备同固件的去重窗口，单位分钟
  /**
   * @example
   * 1
   */
  dedupExpireMinutes?: number;
  // 租户级设置锁版本，以字符串返回，更新设置时作为 expectedLockVersion 回传
  /**
   * @example
   * 1
   */
  lockVersion?: string;
  // 产品策略列表
  /**
   * @example
   * undefined
   */
  productConfigs?: ContinuousOtaOpenApiPolicyResponse[];
  static names(): { [key: string]: string } {
    return {
      tenantId: 'tenant_id',
      tenantName: 'tenant_name',
      enabled: 'enabled',
      dedupExpireMinutes: 'dedup_expire_minutes',
      lockVersion: 'lock_version',
      productConfigs: 'product_configs',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenantId: 'string',
      tenantName: 'string',
      enabled: 'boolean',
      dedupExpireMinutes: 'number',
      lockVersion: 'string',
      productConfigs: { 'type': 'array', 'itemType': ContinuousOtaOpenApiPolicyResponse },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 发行设备
export class DistributeDevice extends $tea.Model {
  // 链上设备Id  （deviceType=DEVICE 时有值)
  /**
   * @example
   * 4533
   */
  chainDeviceId?: string;
  // 设备id
  /**
   * @example
   * 1122
   */
  deviceId: string;
  // 发行设备Id
  /**
   * @example
   * 4455
   */
  distributeDeviceId: string;
  // 场景码
  /**
   * @example
   * SCENE
   */
  scene: string;
  // 设备类型 DEVICE : 设备 、PERIPHERAL : 外围设备
  /**
   * @example
   * PERIPHERAL
   */
  deviceType: string;
  // 链上外围设备Id（deviceType=PERIPHERAL 时有值)
  /**
   * @example
   * 123123
   */
  chainPeripheralId?: string;
  // 设备状态，取值范围：NORMAL、OFFLINE、UNREGISTER
  /**
   * @example
   * NORMAL
   */
  deviceStatus?: string;
  static names(): { [key: string]: string } {
    return {
      chainDeviceId: 'chain_device_id',
      deviceId: 'device_id',
      distributeDeviceId: 'distribute_device_id',
      scene: 'scene',
      deviceType: 'device_type',
      chainPeripheralId: 'chain_peripheral_id',
      deviceStatus: 'device_status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      chainDeviceId: 'string',
      deviceId: 'string',
      distributeDeviceId: 'string',
      scene: 'string',
      deviceType: 'string',
      chainPeripheralId: 'string',
      deviceStatus: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备概览统计信息
export class DeviceOverViewResponse extends $tea.Model {
  // 设备品类名称
  /**
   * @example
   * test_category
   */
  deviceCategoryName: string;
  // 设备总数
  /**
   * @example
   * 2000
   */
  deviceTotal: number;
  static names(): { [key: string]: string } {
    return {
      deviceCategoryName: 'device_category_name',
      deviceTotal: 'device_total',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceCategoryName: 'string',
      deviceTotal: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 手机型号信息
export class PhoneInfo extends $tea.Model {
  // 颜色
  /**
   * @example
   * 红色
   */
  colour: string;
  // 色值
  /**
   * @example
   * #BA0F2F
   */
  colourNumber: string;
  // 内存大小
  /**
   * @example
   * 128GB
   */
  memory: string;
  static names(): { [key: string]: string } {
    return {
      colour: 'colour',
      colourNumber: 'colour_number',
      memory: 'memory',
    };
  }

  static types(): { [key: string]: any } {
    return {
      colour: 'string',
      colourNumber: 'string',
      memory: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品数字指纹信息
export class GoodsDigitalFingerprintInfo extends $tea.Model {
  // 品类
  /**
   * @example
   * 奢侈品
   */
  category: string;
  // 品牌
  /**
   * @example
   * GUCCI
   */
  brand: string;
  // 款式
  /**
   * @example
   * Gucci Diana
   */
  style: string;
  // 商品数字指纹鉴定点列表
  /**
   * @example
   * [{"sub_point_name":"正面","image_url":"http://xxxx1001"},{"sub_point_name":"背面","image_url":"http://xxxx1002"}]
   */
  goodsPoints: GoodsDigitalFingerprintPoint[];
  // 商品id
  /**
   * @example
   * goodsId
   */
  goodsId: string;
  static names(): { [key: string]: string } {
    return {
      category: 'category',
      brand: 'brand',
      style: 'style',
      goodsPoints: 'goods_points',
      goodsId: 'goods_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      category: 'string',
      brand: 'string',
      style: 'string',
      goodsPoints: { 'type': 'array', 'itemType': GoodsDigitalFingerprintPoint },
      goodsId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 具备实体权限访问者更新请求
export class DidUpdateTenantReq extends $tea.Model {
  // 待更新实体身份did
  /**
   * @example
   * "did:iot_xxxxx"
   */
  thingDid: string;
  // 待更新访问者列表
  /**
   * @example
   * ["",""]
   */
  tenantList: string[];
  // 权限角色
  // TENANT_ROLE_OWNER
  // TENANT_ROLE_USER
  // TENANT_ROLE_OBSERVER
  /**
   * @example
   * TENANT_ROLE_OWNER
   */
  tenantRole: string;
  // 增加权限：THINGS_OP_MODE_ADD
  // 删除权限：THINGS_OP_MODE_REMOVE
  /**
   * @example
   * THINGS_OP_MODE_ADD
   */
  opMode: string;
  static names(): { [key: string]: string } {
    return {
      thingDid: 'thing_did',
      tenantList: 'tenant_list',
      tenantRole: 'tenant_role',
      opMode: 'op_mode',
    };
  }

  static types(): { [key: string]: any } {
    return {
      thingDid: 'string',
      tenantList: { 'type': 'array', 'itemType': 'string' },
      tenantRole: 'string',
      opMode: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 上链数据
export class CollectInfo extends $tea.Model {
  // 资产ID
  /**
   * @example
   * 56165431
   */
  assetId: string;
  // 数据资产类型
  /**
   * @example
   * LOCK
   */
  dataScene: string;
  // 资产数据内容，业务要上链的数据JSON格式
  /**
   * @example
   * {"a":xx,"b":xx}
   */
  assetData: string;
  // 上链数据采集id
  /**
   * @example
   * 289hj98u
   */
  collectId: string;
  static names(): { [key: string]: string } {
    return {
      assetId: 'asset_id',
      dataScene: 'data_scene',
      assetData: 'asset_data',
      collectId: 'collect_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      assetId: 'string',
      dataScene: 'string',
      assetData: 'string',
      collectId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// id,name
export class IdListView extends $tea.Model {
  // 数据id
  /**
   * @example
   * 10
   */
  dataId: number;
  // 数据名称
  /**
   * @example
   * name
   */
  dataName: string;
  static names(): { [key: string]: string } {
    return {
      dataId: 'data_id',
      dataName: 'data_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataId: 'number',
      dataName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品数字指纹鉴定结果
export class GoodsDigitalFingerprintIdentifyResultData extends $tea.Model {
  // 鉴定结果
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  // 鉴定结果描述
  /**
   * @example
   * 描述
   */
  description: string;
  // 商品数字指纹鉴定点鉴定结果列表
  /**
   * @example
   * {"sub_point_name":"正面","result":"REAL","grade":"0.92"}
   */
  pointIdentificationResults: GoodsDigitalFingerprintPointIdentificationResult[];
  static names(): { [key: string]: string } {
    return {
      identificationResult: 'identification_result',
      description: 'description',
      pointIdentificationResults: 'point_identification_results',
    };
  }

  static types(): { [key: string]: any } {
    return {
      identificationResult: 'string',
      description: 'string',
      pointIdentificationResults: { 'type': 'array', 'itemType': GoodsDigitalFingerprintPointIdentificationResult },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 部标设备数据
export class JtData extends $tea.Model {
  // 数据的可信平台唯一ID
  /**
   * @example
   * 123
   */
  trustiotId: number;
  // IoT可信平台设备唯一ID
  /**
   * @example
   * 123
   */
  trustiotEntityId: number;
  // 上报原文解析处理之后的数据
  /**
   * @example
   * processed_content
   */
  processedContent: string;
  // 和上一次上报数据里程对比，新增的里程数
  /**
   * @example
   * 123
   */
  deltaMileage?: number;
  // 正常位置信息：LOCATION
  // 告警信息：ALARM_BASIC、 ALARM_ADAS、 ALARM_DSM、 ALARM_ACCELEROMETER
  /**
   * @example
   * 数据标识
   */
  bizType: string;
  // 告警子类型
  // //ADAS
  // 10001: 前向碰撞报警
  // 10002: 车辆偏离报警
  // 10003: 车距过近报警
  // 10004: 行人碰撞报警
  // 10005: 频繁变道报警
  // 10006: 道路标识超限报警
  // 10007: 障碍物报警 //10008~10015 保留
  // 10016: 道路标志识别事件
  // 10017: 主动抓拍事件 //10018~10031 保留
  // //DSM
  // 10101: 疲劳驾驶报警
  // 10102: 接打电话报警
  // 10103: 抽烟报警报警
  // 10104: 分神驾驶报警
  // 10105: 驾驶员异常报警 //10106~10115 保留
  // 10116: 自动抓拍事件
  // 10117: 驾驶员变更事件 //10118~10031 保留
  // //加速度
  // 11701: 急加速
  // 11702: 急减速
  // 11703: 急转弯
  /**
   * @example
   * 10001
   */
  alarmSubType?: number;
  // 关联设备唯一ID
  /**
   * @example
   * 123
   */
  relatedTrustEntityId?: string;
  // 日报日期
  /**
   * @example
   * 2023-12-01
   */
  reportDate?: string;
  static names(): { [key: string]: string } {
    return {
      trustiotId: 'trustiot_id',
      trustiotEntityId: 'trustiot_entity_id',
      processedContent: 'processed_content',
      deltaMileage: 'delta_mileage',
      bizType: 'biz_type',
      alarmSubType: 'alarm_sub_type',
      relatedTrustEntityId: 'related_trust_entity_id',
      reportDate: 'report_date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      trustiotId: 'number',
      trustiotEntityId: 'number',
      processedContent: 'string',
      deltaMileage: 'number',
      bizType: 'string',
      alarmSubType: 'number',
      relatedTrustEntityId: 'string',
      reportDate: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 通过设备ID注册发行时的设备参数
export class RegByDeviceIdParm extends $tea.Model {
  // 一般是业务上唯一的设备ID/资产编码
  /**
   * @example
   * 1122
   */
  deviceId: string;
  // 数据模型ID
  /**
   * @example
   * 7033986596836630528
   */
  deviceDataModelId?: string;
  // 固定填写RAW_DATA
  /**
   * @example
   * RAW_DATA
   */
  deviceFeature?: string;
  // true : 设备ID已存在时返回存在的设备关联字段;
  // false : 设备ID已存在时直接抛出异常；
  /**
   * @example
   * true, false
   */
  withExistDeviceId?: boolean;
  // 设备类型编码，联系蚂蚁侧获取设备类型编码
  deviceTypeCode: number;
  // 设备单价 单位：分
  /**
   * @example
   * 1000
   */
  initialPrice?: number;
  // 出厂时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  factoryTime?: string;
  // 投放时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  releaseTime?: string;
  // 额外信息，联系蚂蚁侧获取参数格式
  /**
   * @example
   * {...}
   */
  extraInfo?: string;
  // 资产所有人标识（统一社会信用代码）
  /**
   * @example
   * 91310101MA1FPCXA3G
   */
  owner?: string;
  // 资产所有人名称
  /**
   * @example
   * 蚂蚁区块链科技（上海）有限公司
   */
  ownerName?: string;
  // 设备IMEI
  /**
   * @example
   * 861037055012207
   */
  deviceImei?: string;
  // 设备名称/设备型号
  /**
   * @example
   * 64.0V30AH
   */
  deviceName?: string;
  // 生产厂商名
  /**
   * @example
   * 浙江一厂
   */
  corpName?: string;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      deviceDataModelId: 'device_data_model_id',
      deviceFeature: 'device_feature',
      withExistDeviceId: 'with_exist_device_id',
      deviceTypeCode: 'device_type_code',
      initialPrice: 'initial_price',
      factoryTime: 'factory_time',
      releaseTime: 'release_time',
      extraInfo: 'extra_info',
      owner: 'owner',
      ownerName: 'owner_name',
      deviceImei: 'device_imei',
      deviceName: 'device_name',
      corpName: 'corp_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      deviceDataModelId: 'string',
      deviceFeature: 'string',
      withExistDeviceId: 'boolean',
      deviceTypeCode: 'number',
      initialPrice: 'number',
      factoryTime: 'string',
      releaseTime: 'string',
      extraInfo: 'string',
      owner: 'string',
      ownerName: 'string',
      deviceImei: 'string',
      deviceName: 'string',
      corpName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// Sdk分页查询结果
export class SdkPageResponse extends $tea.Model {
  // 页数
  // 
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  // 
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  // 
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  // 
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: SdkModel[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': SdkModel },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic-应用列表信息
export class IotbasicAppManagerPageInfo extends $tea.Model {
  // 应用类型
  /**
   * @example
   * apk
   */
  fileFormat: string;
  // 应用大小
  fileSize: number;
  // 应用模块名称
  /**
   * @example
   * 温控设备客户端
   */
  moduleName: string;
  // 设备品类code
  /**
   * @example
   * code
   */
  deviceCategory: string;
  // 设备品类名称
  /**
   * @example
   * name
   */
  deviceCategoryName: string;
  // 应用模块包名
  /**
   * @example
   * packageName
   */
  packageName: string;
  // 应用描述
  /**
   * @example
   * desc
   */
  remark?: string;
  // 应用版本号
  /**
   * @example
   * 1.0
   */
  apkVersion: string;
  // 应用包类型（整包：0/差分：1）
  /**
   * @example
   * 0
   */
  apkType: number;
  // 应用名称
  /**
   * @example
   * apkName
   */
  apkName: string;
  // 应用包id
  /**
   * @example
   * apkId
   */
  apkId: string;
  // 下载次数
  /**
   * @example
   * 0
   */
  downloadCount: number;
  // 安装次数
  /**
   * @example
   * 0
   */
  installCount: number;
  // 设备型号
  /**
   * @example
   * model
   */
  deviceModel?: string;
  static names(): { [key: string]: string } {
    return {
      fileFormat: 'file_format',
      fileSize: 'file_size',
      moduleName: 'module_name',
      deviceCategory: 'device_category',
      deviceCategoryName: 'device_category_name',
      packageName: 'package_name',
      remark: 'remark',
      apkVersion: 'apk_version',
      apkType: 'apk_type',
      apkName: 'apk_name',
      apkId: 'apk_id',
      downloadCount: 'download_count',
      installCount: 'install_count',
      deviceModel: 'device_model',
    };
  }

  static types(): { [key: string]: any } {
    return {
      fileFormat: 'string',
      fileSize: 'number',
      moduleName: 'string',
      deviceCategory: 'string',
      deviceCategoryName: 'string',
      packageName: 'string',
      remark: 'string',
      apkVersion: 'string',
      apkType: 'number',
      apkName: 'string',
      apkId: 'string',
      downloadCount: 'number',
      installCount: 'number',
      deviceModel: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 模块版本树形节点
export class ModuleVersionTreeNode extends $tea.Model {
  // 模块名称
  /**
   * @example
   * BLE
   */
  moduleName?: string;
  // 版本号列表
  /**
   * @example
   * undefined
   */
  versions?: string[];
  static names(): { [key: string]: string } {
    return {
      moduleName: 'module_name',
      versions: 'versions',
    };
  }

  static types(): { [key: string]: any } {
    return {
      moduleName: 'string',
      versions: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 授权设备清单
export class DeviceScopeItem extends $tea.Model {
  // 场景码
  /**
   * @example
   * SCENE_001
   */
  scene: string;
  // 客户侧 deviceId 列表
  /**
   * @example
   * DEV001
   */
  deviceList: string[];
  static names(): { [key: string]: string } {
    return {
      scene: 'scene',
      deviceList: 'device_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      scene: 'string',
      deviceList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 四轮车驾驶事件
export class FourWheelerCarEvent extends $tea.Model {
  // 驾驶事件的类型，如正常驾驶、碰撞、急转弯、启动熄火等。
  /**
   * @example
   * 1
   */
  eventType: string;
  // 驾驶事件的结束时间
  /**
   * @example
   * 1736152040551
   */
  endTime: number;
  // 驾驶事件发生地点的经度坐标
  /**
   * @example
   * 121.4737
   */
  lng: string;
  // 驾驶事件发生地点的纬度坐标
  /**
   * @example
   * 31.2304
   */
  lat: string;
  // 驾驶事件开始的速度
  /**
   * @example
   * 60
   */
  startSpeed?: string;
  // 驾驶事件结束时的速度
  /**
   * @example
   * 45
   */
  endSpeed?: string;
  // 驾驶过程中的平均速度
  /**
   * @example
   * 52.5
   */
  averageSpeed?: string;
  // 驾驶过程中车辆的转弯角度
  /**
   * @example
   * 90
   */
  turningAngle?: string;
  // 驾驶事件的持续时间（以秒为单位)
  /**
   * @example
   * 10
   */
  duration?: string;
  static names(): { [key: string]: string } {
    return {
      eventType: 'event_type',
      endTime: 'end_time',
      lng: 'lng',
      lat: 'lat',
      startSpeed: 'start_speed',
      endSpeed: 'end_speed',
      averageSpeed: 'average_speed',
      turningAngle: 'turning_angle',
      duration: 'duration',
    };
  }

  static types(): { [key: string]: any } {
    return {
      eventType: 'string',
      endTime: 'number',
      lng: 'string',
      lat: 'string',
      startSpeed: 'string',
      endSpeed: 'string',
      averageSpeed: 'string',
      turningAngle: 'string',
      duration: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 查询设备列表结构体
export class IotBasicDeviceQueryResponse extends $tea.Model {
  // 设备名称	
  // 
  /**
   * @example
   * 智能防疫一体机
   */
  deviceName: string;
  // 设备序列号
  /**
   * @example
   * CN12300x
   */
  deviceSn: string;
  // 设备品类名称	
  /**
   * @example
   * 智能防疫机
   */
  deviceCategoryName: string;
  // 设备型号
  /**
   * @example
   * PL10
   */
  deviceModel: string;
  // 设备状态
  /**
   * @example
   * online
   */
  deviceStatus?: string;
  // 设备安装位置
  /**
   * @example
   * 浙江省杭州市西湖区 
   */
  location?: string;
  // 设备注册时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  registerTime: string;
  // 设备厂商
  /**
   * @example
   * 蚂蚁数科
   */
  corpName: string;
  // 租户ID
  /**
   * @example
   * 2088xx
   */
  tenantId: string;
  // 客户名称
  /**
   * @example
   * 测试客户xx 
   */
  customerName: string;
  // 异常错误码
  /**
   * @example
   * SMILE_INIT_ERROR
   */
  abnormalCode?: string;
  // 设备唯一身份id
  /**
   * @example
   * did:private:12dsadadadf 
   */
  deviceDid?: string;
  // 账号ID
  /**
   * @example
   * 12321321
   */
  accountId: string;
  // 账户名称
  /**
   * @example
   * 张三
   */
  accountName: string;
  // 设备服务状态
  /**
   * @example
   * INIT
   */
  serviceStatus: string;
  // 应用版本号
  /**
   * @example
   * 1.1.13
   */
  appVersion: string;
  // 服务有效期
  /**
   * @example
   * 2024-4-01
   */
  validityTime?: string;
  static names(): { [key: string]: string } {
    return {
      deviceName: 'device_name',
      deviceSn: 'device_sn',
      deviceCategoryName: 'device_category_name',
      deviceModel: 'device_model',
      deviceStatus: 'device_status',
      location: 'location',
      registerTime: 'register_time',
      corpName: 'corp_name',
      tenantId: 'tenant_id',
      customerName: 'customer_name',
      abnormalCode: 'abnormal_code',
      deviceDid: 'device_did',
      accountId: 'account_id',
      accountName: 'account_name',
      serviceStatus: 'service_status',
      appVersion: 'app_version',
      validityTime: 'validity_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceName: 'string',
      deviceSn: 'string',
      deviceCategoryName: 'string',
      deviceModel: 'string',
      deviceStatus: 'string',
      location: 'string',
      registerTime: 'string',
      corpName: 'string',
      tenantId: 'string',
      customerName: 'string',
      abnormalCode: 'string',
      deviceDid: 'string',
      accountId: 'string',
      accountName: 'string',
      serviceStatus: 'string',
      appVersion: 'string',
      validityTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租户关联信息请求结构体
export class TenantBindInfoReq extends $tea.Model {
  // 租户关联扩展信息
  /**
   * @example
   * "CN,北京"
   */
  extension?: string;
  // 业务类型，默认空
  /**
   * @example
   * null
   */
  bizType?: string;
  // 组织机构代码，可为中文
  /**
   * @example
   * "12345"
   */
  tenantUid: string;
  // 组织结构名称
  /**
   * @example
   * "xx公司xx部门"
   */
  userName: string;
  static names(): { [key: string]: string } {
    return {
      extension: 'extension',
      bizType: 'biz_type',
      tenantUid: 'tenant_uid',
      userName: 'user_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      extension: 'string',
      bizType: 'string',
      tenantUid: 'string',
      userName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic设备模型固定属性失败内容
export class IotbasicDeviceModelFixedAttributeFailInfo extends $tea.Model {
  // 属性说明
  /**
   * @example
   * name
   */
  attributeName: string;
  // 属性名称
  /**
   * @example
   * value
   */
  attributeValue: string;
  // 数据值类型 字符串：string 数字：long
  /**
   * @example
   * string
   */
  dataType: string;
  // dataType为string时，表示数据长度最小值 dataType为long时，表示数据范围最小值
  dataRangeMin: number;
  // dataType为string时，表示数据长度最大值 dataType为long时，表示数据范围最大值
  dataRangeMax: number;
  // 失败code
  /**
   * @example
   * code
   */
  errorCode: string;
  // 失败消息
  /**
   * @example
   * message
   */
  errorMessage: string;
  static names(): { [key: string]: string } {
    return {
      attributeName: 'attribute_name',
      attributeValue: 'attribute_value',
      dataType: 'data_type',
      dataRangeMin: 'data_range_min',
      dataRangeMax: 'data_range_max',
      errorCode: 'error_code',
      errorMessage: 'error_message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      attributeName: 'string',
      attributeValue: 'string',
      dataType: 'string',
      dataRangeMin: 'number',
      dataRangeMax: 'number',
      errorCode: 'string',
      errorMessage: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 溯源码比对请求体
export class BaiQrcodeComparisonReqData extends $tea.Model {
  // 扫码操作id，多次请求的trace_id相同代表短时间内在扫同一个码
  /**
   * @example
   * trace_id_001
   */
  traceId: string;
  // query图片定位信息
  queryImageLocation: BaiResourceLocation;
  // gallery图片定位信息
  galleryImageLocation: BaiResourceLocation;
  // 是否允许降级
  /**
   * @example
   * true, false
   */
  downgrade: boolean;
  static names(): { [key: string]: string } {
    return {
      traceId: 'trace_id',
      queryImageLocation: 'query_image_location',
      galleryImageLocation: 'gallery_image_location',
      downgrade: 'downgrade',
    };
  }

  static types(): { [key: string]: any } {
    return {
      traceId: 'string',
      queryImageLocation: BaiResourceLocation,
      galleryImageLocation: BaiResourceLocation,
      downgrade: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 仓库实体身份附加参数请求结构体，应用在注册/更新API的ThingExtraParams
export class WarehouseReqModel extends $tea.Model {
  // 详细地址
  /**
   * @example
   * 北京海淀区
   */
  address?: string;
  // 面积 平方米单位*1e4
  /**
   * @example
   * 1000000
   */
  area?: number;
  // 海拔 米单位*1e2
  /**
   * @example
   * 0
   */
  elevation?: number;
  // 仓库高度 米单位*1e2
  /**
   * @example
   * 1000
   */
  height?: number;
  // 纬度 度数单位*1e9
  /**
   * @example
   * 0
   */
  latitude?: number;
  // 经度 度数单位*1e9
  /**
   * @example
   * 35000000000
   */
  longitude?: number;
  // 所在国家，中国
  /**
   * @example
   * 中国
   */
  nation?: string;
  // 其他信息
  /**
   * @example
   * "自定义"
   */
  otherInfo?: string;
  // 仓库状态, AVAILABLE, IN_USE, DELETED, 自定义
  /**
   * @example
   * "AVAILABLE"
   */
  status?: string;
  // 仓库类型
  /**
   * @example
   * "自定义"
   */
  type?: string;
  static names(): { [key: string]: string } {
    return {
      address: 'address',
      area: 'area',
      elevation: 'elevation',
      height: 'height',
      latitude: 'latitude',
      longitude: 'longitude',
      nation: 'nation',
      otherInfo: 'other_info',
      status: 'status',
      type: 'type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      address: 'string',
      area: 'number',
      elevation: 'number',
      height: 'number',
      latitude: 'number',
      longitude: 'number',
      nation: 'string',
      otherInfo: 'string',
      status: 'string',
      type: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 统一物联设备响应体
export class IotxDeviceResponse extends $tea.Model {
  // 主键id
  /**
   * @example
   * 656431049086242816
   */
  id?: string;
  // 创建时间
  /**
   * @example
   * 2026-07-14 15:54:45
   */
  gmtCreate?: string;
  // 更新时间
  /**
   * @example
   * 2026-07-14 15:54:45
   */
  gmtModified?: string;
  // 租户id
  /**
   * @example
   * XQBKTRQV
   */
  tenantId?: string;
  // 使用租户id
  /**
   * @example
   * XQBKTRQV
   */
  usageTenantId?: string;
  // 设备名称
  /**
   * @example
   * FF9999995FF1020260409B6305762869
   */
  deviceName?: string;
  // 产品key
  /**
   * @example
   * iiH0DAhcM46xR1Bm
   */
  productKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // 设备昵称
  /**
   * @example
   * 604C6472CDA911149D5F88D869452848
   */
  nickName?: string;
  // 设备秘钥
  /**
   * @example
   * 7f0f205e13d2a3fbe6e2117dc0771745
   */
  deviceSecret?: string;
  // 设备状态
  /**
   * @example
   * ONLINE
   */
  deviceStatus?: string;
  // 禁用状态：0-未禁用；1-已禁用
  /**
   * @example
   * 0
   */
  disableStatus?: string;
  // ekyt设备唯一标识
  /**
   * @example
   * FF9999995FF1020260409A0C53CC331F
   */
  tuid?: string;
  // 可信产品唯一标识
  /**
   * @example
   * rSJhq6L0DcALjUlEW0
   */
  trustProductKey?: string;
  // 可信物联唯一设备标识
  /**
   * @example
   * device_7447891005096624128
   */
  trustDeviceId?: string;
  // ota固件版本号
  /**
   * @example
   * {"CAT1_OTA":"1.0.4","BLE":"1.0.2"}
   */
  otaVersion?: string;
  // 设备注册时间
  /**
   * @example
   * 2026-04-09 14:21:14
   */
  registTime?: string;
  // 设备激活时间
  /**
   * @example
   * 2026-04-14 12:40:24
   */
  activeTime?: string;
  // 最近在线时间
  /**
   * @example
   * 2026-04-15 09:51:48
   */
  lastOnlineTime?: string;
  // 最近离线时间
  /**
   * @example
   * 2026-04-15 09:51:49
   */
  lastOfflineTime?: string;
  // 最近通讯时间
  /**
   * @example
   * 2026-04-15 09:51:47
   */
  lastCommunicationTime?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      tenantId: 'tenant_id',
      usageTenantId: 'usage_tenant_id',
      deviceName: 'device_name',
      productKey: 'product_key',
      productName: 'product_name',
      nickName: 'nick_name',
      deviceSecret: 'device_secret',
      deviceStatus: 'device_status',
      disableStatus: 'disable_status',
      tuid: 'tuid',
      trustProductKey: 'trust_product_key',
      trustDeviceId: 'trust_device_id',
      otaVersion: 'ota_version',
      registTime: 'regist_time',
      activeTime: 'active_time',
      lastOnlineTime: 'last_online_time',
      lastOfflineTime: 'last_offline_time',
      lastCommunicationTime: 'last_communication_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'string',
      gmtCreate: 'string',
      gmtModified: 'string',
      tenantId: 'string',
      usageTenantId: 'string',
      deviceName: 'string',
      productKey: 'string',
      productName: 'string',
      nickName: 'string',
      deviceSecret: 'string',
      deviceStatus: 'string',
      disableStatus: 'string',
      tuid: 'string',
      trustProductKey: 'string',
      trustDeviceId: 'string',
      otaVersion: 'string',
      registTime: 'string',
      activeTime: 'string',
      lastOnlineTime: 'string',
      lastOfflineTime: 'string',
      lastCommunicationTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 实例信息列表
export class InstanceInfo extends $tea.Model {
  // 实例id
  /**
   * @example
   * 设备001
   */
  instanceId: string;
  // 实例名称
  /**
   * @example
   * 12313
   */
  instanceName: string;
  static names(): { [key: string]: string } {
    return {
      instanceId: 'instance_id',
      instanceName: 'instance_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      instanceId: 'string',
      instanceName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备不可操作标识类
export class DeviceDisableData extends $tea.Model {
  // 设备sn号
  /**
   * @example
   * sn123
   */
  deviceSn: string;
  // 厂商
  /**
   * @example
   * telpo
   */
  corpName: string;
  static names(): { [key: string]: string } {
    return {
      deviceSn: 'device_sn',
      corpName: 'corp_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceSn: 'string',
      corpName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备属性关系对象
export class IotDeviceAttributeRelationshipData extends $tea.Model {
  // id
  /**
   * @example
   * 1
   */
  id?: number;
  // 设备品类名称
  /**
   * @example
   * 智能防疫机一体机
   */
  deviceCategory: string;
  // 关系类型
  /**
   * @example
   * CORP
   */
  relationType: string;
  // 厂商名称
  /**
   * @example
   * 天波
   */
  corpName?: string;
  // 设备型号
  /**
   * @example
   * TPS980
   */
  deviceModel?: string;
  // 设备规格
  /**
   * @example
   * 安卓标准版
   */
  deviceSpecs?: string;
  // 硬件模块
  /**
   * @example
   * 测温头
   */
  hardwareModule?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      deviceCategory: 'device_category',
      relationType: 'relation_type',
      corpName: 'corp_name',
      deviceModel: 'device_model',
      deviceSpecs: 'device_specs',
      hardwareModule: 'hardware_module',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      deviceCategory: 'string',
      relationType: 'string',
      corpName: 'string',
      deviceModel: 'string',
      deviceSpecs: 'string',
      hardwareModule: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 创建订单失败的返回结构体
export class InsertPurchaseOrderFailInfo extends $tea.Model {
  // 订单ID
  /**
   * @example
   * safsafafafa
   */
  orderId: string;
  // 订单保存失败的原因
  /**
   * @example
   * fasfasfasfa
   */
  failReason: string;
  static names(): { [key: string]: string } {
    return {
      orderId: 'order_id',
      failReason: 'fail_reason',
    };
  }

  static types(): { [key: string]: any } {
    return {
      orderId: 'string',
      failReason: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 菜鸟分拣机设备监控信息
export class ScfLeaseEqpInfo extends $tea.Model {
  // 设备类型
  /**
   * @example
   * 分拣机
   */
  deviceType?: string;
  // 运营日期
  /**
   * @example
   * 20210720
   */
  operationDate?: string;
  // 修改时间
  /**
   * @example
   * 2021-07-20 14:08:17
   */
  gmtModified?: string;
  // 维修金比例
  /**
   * @example
   * 50
   */
  maintenanceMoney?: string;
  // 当日设备维修记录
  /**
   * @example
   * error
   */
  maintainRecord?: string;
  // 设备识别号
  /**
   * @example
   * 10010100101
   */
  deviceNo?: string;
  // 创建时间
  /**
   * @example
   * 2021-07-20 14:08:17
   */
  gmtCreate?: string;
  // 当日分拣单数
  /**
   * @example
   * 131222
   */
  sortingNum?: string;
  // 当日运营时长,单位分钟
  /**
   * @example
   * 1231321
   */
  operationMinute?: string;
  // 04:00-16:00分拣单数/（派件分拣单数）
  /**
   * @example
   * 130012
   */
  amNum?: string;
  // 16:00-04:00分拣单数/ （揽件分拣单数)
  /**
   * @example
   * 1210
   */
  pmNum?: string;
  // id
  /**
   * @example
   * 3
   */
  id?: string;
  // 设备验收日期
  /**
   * @example
   * 2021-07-20 11:33:59
   */
  deviceAcceptanceDate?: string;
  // 数据更新时间
  /**
   * @example
   * 2021-07-20 11:32:35
   */
  dataUpdateTime?: string;
  static names(): { [key: string]: string } {
    return {
      deviceType: 'device_type',
      operationDate: 'operation_date',
      gmtModified: 'gmt_modified',
      maintenanceMoney: 'maintenance_money',
      maintainRecord: 'maintain_record',
      deviceNo: 'device_no',
      gmtCreate: 'gmt_create',
      sortingNum: 'sorting_num',
      operationMinute: 'operation_minute',
      amNum: 'am_num',
      pmNum: 'pm_num',
      id: 'id',
      deviceAcceptanceDate: 'device_acceptance_date',
      dataUpdateTime: 'data_update_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceType: 'string',
      operationDate: 'string',
      gmtModified: 'string',
      maintenanceMoney: 'string',
      maintainRecord: 'string',
      deviceNo: 'string',
      gmtCreate: 'string',
      sortingNum: 'string',
      operationMinute: 'string',
      amNum: 'string',
      pmNum: 'string',
      id: 'string',
      deviceAcceptanceDate: 'string',
      dataUpdateTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 定时任务项（IoTAgent task.list 响应 items 元素）
export class OpenApiTaskItem extends $tea.Model {
  // 任务 ID
  /**
   * @example
   * task-8f3a2c
   */
  taskId: string;
  // 业务幂等键；同一指令重复发起不重复注册
  /**
   * @example
   * remind-medicine-0800
   */
  businessKey?: string;
  // 任务标题
  /**
   * @example
   * 吃药提醒
   */
  title: string;
  // 任务类型（对话内注册的提醒类为 SCHEDULE_REMINDER）
  /**
   * @example
   * SCHEDULE_REMINDER
   */
  taskType: string;
  // 任务状态：ACTIVE/PAUSED/CANCELLED
  /**
   * @example
   * ACTIVE
   */
  status: string;
  // 触发类型：CRON 周期 / AT 一次性
  /**
   * @example
   * CRON
   */
  triggerType: string;
  // cron 表达式（CRON 任务，6 位 quartz 格式；AT 任务为空）
  /**
   * @example
   * 0 0 20 * * ?
   */
  cronExpr?: string;
  // 一次性触发时间（AT 任务，ISO-8601；CRON 任务为空）
  /**
   * @example
   * 2026-11-28T08:00:00+08:00
   */
  fireAt?: string;
  // 下次触发时间（ISO-8601；已暂停/取消为空）
  /**
   * @example
   * 2026-11-27T20:00:00+08:00
   */
  nextFireAt?: string;
  // 任务过期时间（ISO-8601，可空）
  /**
   * @example
   * 2026-12-31T23:59:59+08:00
   */
  expireAt?: string;
  static names(): { [key: string]: string } {
    return {
      taskId: 'task_id',
      businessKey: 'business_key',
      title: 'title',
      taskType: 'task_type',
      status: 'status',
      triggerType: 'trigger_type',
      cronExpr: 'cron_expr',
      fireAt: 'fire_at',
      nextFireAt: 'next_fire_at',
      expireAt: 'expire_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      taskId: 'string',
      businessKey: 'string',
      title: 'string',
      taskType: 'string',
      status: 'string',
      triggerType: 'string',
      cronExpr: 'string',
      fireAt: 'string',
      nextFireAt: 'string',
      expireAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 房源信息同步实体类
export class HouseInfo extends $tea.Model {
  // 房源唯一ID
  /**
   * @example
   * a87
   */
  houseId: string;
  // 租赁模式
  /**
   * @example
   * 合租
   */
  leaseMode?: string;
  // 面积平方
  /**
   * @example
   * 120㎡
   */
  acreage?: string;
  // 房源类型：0住宅、1别墅、
  // 2商铺、3写字楼
  /**
   * @example
   * 0
   */
  structure: number;
  // 房屋地址
  /**
   * @example
   * hz
   */
  addr?: string;
  // 门锁设备DID
  /**
   * @example
   * L91923
   */
  lockId?: string;
  // 电表设备DID
  /**
   * @example
   * A87345
   */
  ammeterId?: string;
  static names(): { [key: string]: string } {
    return {
      houseId: 'house_id',
      leaseMode: 'lease_mode',
      acreage: 'acreage',
      structure: 'structure',
      addr: 'addr',
      lockId: 'lock_id',
      ammeterId: 'ammeter_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      houseId: 'string',
      leaseMode: 'string',
      acreage: 'string',
      structure: 'number',
      addr: 'string',
      lockId: 'string',
      ammeterId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 全局模型目录条目（IoTAgent model.list 响应 items 元素）；思考等级为受控选项，未声明思考策略的模型不输出 thinking_policy/supported_efforts/default_effort
export class OpenApiModelItem extends $tea.Model {
  // 模型目录稳定键（chat model_key 提交该值）
  /**
   * @example
   * dtmaas/deepseek-v4.1-flash
   */
  modelKey: string;
  // 模型供应商
  /**
   * @example
   * dtmaas-default
   */
  supplierId: string;
  // 上游模型标识
  /**
   * @example
   * deepseek-v4.1-flash-1017
   */
  upstreamModelId: string;
  // 展示显示名
  /**
   * @example
   * DeepSeek V4.1 Flash (DTMaaS)
   */
  displayName: string;
  // 能力位列表（TEXT/VISION/OMNI/ASR/TTS/EMBEDDING/IMAGE_GEN/VOICE_CLONE）
  /**
   * @example
   * undefined
   */
  capabilities: string[];
  // 是否该能力位的平台默认模型
  /**
   * @example
   * false
   */
  isDefault: boolean;
  // 启用状态（ACTIVE）
  /**
   * @example
   * ACTIVE
   */
  status: string;
  // 思考策略（受控选项，未声明不输出）
  /**
   * @example
   * OPENAI_REASONING_EFFORT
   */
  thinkingPolicy?: string;
  // 支持的思考等级（受控选项，未声明不输出）
  /**
   * @example
   * undefined
   */
  supportedEfforts?: string[];
  // 默认思考等级（受控选项，未声明不输出）
  /**
   * @example
   * low
   */
  defaultEffort?: string;
  // 上下文窗口 token 数
  /**
   * @example
   * 1000000
   */
  contextWindow: number;
  // 最大输出 token 数
  /**
   * @example
   * 16384
   */
  maxOutputTokens: number;
  static names(): { [key: string]: string } {
    return {
      modelKey: 'model_key',
      supplierId: 'supplier_id',
      upstreamModelId: 'upstream_model_id',
      displayName: 'display_name',
      capabilities: 'capabilities',
      isDefault: 'is_default',
      status: 'status',
      thinkingPolicy: 'thinking_policy',
      supportedEfforts: 'supported_efforts',
      defaultEffort: 'default_effort',
      contextWindow: 'context_window',
      maxOutputTokens: 'max_output_tokens',
    };
  }

  static types(): { [key: string]: any } {
    return {
      modelKey: 'string',
      supplierId: 'string',
      upstreamModelId: 'string',
      displayName: 'string',
      capabilities: { 'type': 'array', 'itemType': 'string' },
      isDefault: 'boolean',
      status: 'string',
      thinkingPolicy: 'string',
      supportedEfforts: { 'type': 'array', 'itemType': 'string' },
      defaultEffort: 'string',
      contextWindow: 'number',
      maxOutputTokens: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 收集信息
export class CollectContent extends $tea.Model {
  // 链上设备ID（与可信设备ID至少填一项）
  /**
   * @example
   * 1122
   */
  chainDeviceId?: string;
  // 可信设备ID（与链上设备ID至少填一项）
  /**
   * @example
   * 7006071575519457281
   */
  trustiotDeviceId?: number;
  // 收集的内容
  /**
   * @example
   * {"name","1"}
   */
  content: string;
  // 对内容的签名
  /**
   * @example
   * wwexe02j
   */
  signature: string;
  // 服务端发送的扩展数据（非可信设备直接产生的数据）
  /**
   * @example
   * {"extraKey":"extraValue"}
   */
  extraData?: string;
  // 数据模型Id
  /**
   * @example
   * 00000001
   */
  dataModelId?: string;
  static names(): { [key: string]: string } {
    return {
      chainDeviceId: 'chain_device_id',
      trustiotDeviceId: 'trustiot_device_id',
      content: 'content',
      signature: 'signature',
      extraData: 'extra_data',
      dataModelId: 'data_model_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      chainDeviceId: 'string',
      trustiotDeviceId: 'number',
      content: 'string',
      signature: 'string',
      extraData: 'string',
      dataModelId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租期信息
export class RentBillItem extends $tea.Model {
  // 租约分期ID
  /**
   * @example
   * 12321321
   */
  billItemId: string;
  // 租约分期名称
  /**
   * @example
   * 第几期
   */
  billItemName?: string;
  // 租期开始日期
  /**
   * @example
   * 2006-01-02 15:04:05
   */
  billItemBegin: string;
  // 租期结束日期 
  /**
   * @example
   * 2006-02-02 15:04:05
   */
  billItemEnd: string;
  // 租约金额
  /**
   * @example
   * 5000
   */
  billItemMoney: string;
  // 租约支付状态
  /**
   * @example
   * 待支付，已支付，支付失败
   */
  paymentState?: string;
  static names(): { [key: string]: string } {
    return {
      billItemId: 'bill_item_id',
      billItemName: 'bill_item_name',
      billItemBegin: 'bill_item_begin',
      billItemEnd: 'bill_item_end',
      billItemMoney: 'bill_item_money',
      paymentState: 'payment_state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      billItemId: 'string',
      billItemName: 'string',
      billItemBegin: 'string',
      billItemEnd: 'string',
      billItemMoney: 'string',
      paymentState: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 上下文占用分析
export class ContextOccupancy extends $tea.Model {
  // 最后一次模型调用的模型名
  /**
   * @example
   * deepseek-flash
   */
  model?: string;
  // 当前上下文占用token数
  /**
   * @example
   * 5000
   */
  estimatedInputTokens?: number;
  // 模型上下文窗口上限
  /**
   * @example
   * 128000
   */
  contextWindowTokens?: number;
  // 上下文占用比率
  /**
   * @example
   * 0.039
   */
  inputWindowRatio?: number;
  // 剩余上下文预算token数
  /**
   * @example
   * 123000
   */
  remainingInputBudgetTokens?: number;
  // 告警级别
  /**
   * @example
   * NORMAL
   */
  warning?: string;
  // 上下文占用分项明细（估算值）：system_prompt=系统提示词, skills=Skill/插件提示词, tool_definitions=工具定义, conversation=对话历史
  /**
   * @example
   * undefined
   */
  contextBreakdown?: ContextBreakdown;
  static names(): { [key: string]: string } {
    return {
      model: 'model',
      estimatedInputTokens: 'estimated_input_tokens',
      contextWindowTokens: 'context_window_tokens',
      inputWindowRatio: 'input_window_ratio',
      remainingInputBudgetTokens: 'remaining_input_budget_tokens',
      warning: 'warning',
      contextBreakdown: 'context_breakdown',
    };
  }

  static types(): { [key: string]: any } {
    return {
      model: 'string',
      estimatedInputTokens: 'number',
      contextWindowTokens: 'number',
      inputWindowRatio: 'number',
      remainingInputBudgetTokens: 'number',
      warning: 'string',
      contextBreakdown: ContextBreakdown,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 溯源二维码生成请求的请求数据
export class BaiQrcodeGenerateReqData extends $tea.Model {
  // 二维码的码值
  /**
   * @example
   * TEST1234567890
   */
  qrcodeContent: string;
  static names(): { [key: string]: string } {
    return {
      qrcodeContent: 'qrcode_content',
    };
  }

  static types(): { [key: string]: any } {
    return {
      qrcodeContent: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 充电明细信息
export class ChargeDetail extends $tea.Model {
  // 开始时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  detailStartTime: string;
  // 结束时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  detailEndTime: string;
  // 时段电价，小数点后4位
  /**
   * @example
   * 10.1010
   */
  elecPrice?: string;
  // 时段服务费价格，小数点后4位
  /**
   * @example
   * 12.6222
   */
  servicePrice?: string;
  // 时段充电量，单位：度，小数点后2位
  /**
   * @example
   * 12.12
   */
  detailPower: string;
  // 时段电费，小数点后2位
  /**
   * @example
   * 10.10
   */
  detailElecMoney?: string;
  // 时段服务费，小数点后2位
  /**
   * @example
   * 10.10
   */
  detailServiceMoney?: string;
  static names(): { [key: string]: string } {
    return {
      detailStartTime: 'detail_start_time',
      detailEndTime: 'detail_end_time',
      elecPrice: 'elec_price',
      servicePrice: 'service_price',
      detailPower: 'detail_power',
      detailElecMoney: 'detail_elec_money',
      detailServiceMoney: 'detail_service_money',
    };
  }

  static types(): { [key: string]: any } {
    return {
      detailStartTime: 'string',
      detailEndTime: 'string',
      elecPrice: 'string',
      servicePrice: 'string',
      detailPower: 'string',
      detailElecMoney: 'string',
      detailServiceMoney: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 可选模型项（I-0133）
export class OpenApiModelInfo extends $tea.Model {
  /**
   * @example
   * undefined
   */
  modelId: string;
  /**
   * @example
   * undefined
   */
  name: string;
  /**
   * @example
   * undefined
   */
  region: string;
  static names(): { [key: string]: string } {
    return {
      modelId: 'model_id',
      name: 'name',
      region: 'region',
    };
  }

  static types(): { [key: string]: any } {
    return {
      modelId: 'string',
      name: 'string',
      region: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 更新设备和空间关联请求结构体
export class UpdateDeviceSpaceReq extends $tea.Model {
  // API要更新的设备DID
  /**
   * @example
   * "did:iot:xxxxx"
   */
  deviceDid: string;
  // 0-全部更新 (暂不支持)
  // 1-添加  
  // 2-删除
  // 
  /**
   * @example
   * 1
   */
  updateMode: number;
  // API要更新的设备部署库位
  /**
   * @example
   * ["did:iot:xxxx","did:iot:xxxxx"]
   */
  deviceSpace: string[];
  static names(): { [key: string]: string } {
    return {
      deviceDid: 'device_did',
      updateMode: 'update_mode',
      deviceSpace: 'device_space',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceDid: 'string',
      updateMode: 'number',
      deviceSpace: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 新增厂商字典时需要传的产品信息
export class AddProductInfo extends $tea.Model {
  // 产品名称
  /**
   * @example
   * 防疫一体机
   */
  productName: string;
  // 产品code
  /**
   * @example
   * face_smart
   */
  productCode: string;
  // 产品描述
  /**
   * @example
   * 智能防疫机
   */
  remark?: string;
  static names(): { [key: string]: string } {
    return {
      productName: 'product_name',
      productCode: 'product_code',
      remark: 'remark',
    };
  }

  static types(): { [key: string]: any } {
    return {
      productName: 'string',
      productCode: 'string',
      remark: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备实体请求结构体，应用在注册/更新API的ThingsExtraParams
export class DeviceRegisterReqModel extends $tea.Model {
  // 保留
  /**
   * @example
   * 0
   */
  authLevel?: number;
  // 设备属性字符串，
  // 阿里云设备类型，填入三元组
  /**
   * @example
   * "设备属性"
   */
  deviceAttribute?: string;
  // 物模型ID，参考其他文档
  /**
   * @example
   * "模型ID"
   */
  deviceModelId?: string;
  // 可传入自定义信息
  /**
   * @example
   * "自定义字段"
   */
  otherInfo?: string;
  // 业务自定义，可以传入该实体的w3c服务节点
  /**
   * @example
   * "服务端点"
   */
  serviceEndpoint?: string;
  // 保留，默认
  //     STATUS_REGISTERED(3)
  /**
   * @example
   * null
   */
  status?: string;
  static names(): { [key: string]: string } {
    return {
      authLevel: 'auth_level',
      deviceAttribute: 'device_attribute',
      deviceModelId: 'device_model_id',
      otherInfo: 'other_info',
      serviceEndpoint: 'service_endpoint',
      status: 'status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authLevel: 'number',
      deviceAttribute: 'string',
      deviceModelId: 'string',
      otherInfo: 'string',
      serviceEndpoint: 'string',
      status: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备远程操作对象
export class DeviceOperateInfo extends $tea.Model {
  // 蚂蚁链iot平台设备ID
  /**
   * @example
   * 213
   */
  deviceDid: string;
  // 设备签名
  /**
   * @example
   * sua8e
   */
  signature: string;
  static names(): { [key: string]: string } {
    return {
      deviceDid: 'device_did',
      signature: 'signature',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceDid: 'string',
      signature: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 会话用量信息
export class SessionUsage extends $tea.Model {
  // 输入Token
  /**
   * @example
   * 1024
   */
  inputTokens: number;
  // 输出token
  /**
   * @example
   * 1024
   */
  outputTokens: number;
  // 总Token
  /**
   * @example
   * 1024
   */
  totalTokens: number;
  // 模型调用次数
  /**
   * @example
   * 1024
   */
  modelCallCount: number;
  // 是否完成
  /**
   * @example
   * true
   */
  complete: boolean;
  // 当前轮次请求耗时
  /**
   * @example
   * 1000
   */
  turnDurationMs: number;
  static names(): { [key: string]: string } {
    return {
      inputTokens: 'input_tokens',
      outputTokens: 'output_tokens',
      totalTokens: 'total_tokens',
      modelCallCount: 'model_call_count',
      complete: 'complete',
      turnDurationMs: 'turn_duration_ms',
    };
  }

  static types(): { [key: string]: any } {
    return {
      inputTokens: 'number',
      outputTokens: 'number',
      totalTokens: 'number',
      modelCallCount: 'number',
      complete: 'boolean',
      turnDurationMs: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链查询实体身份请求结构体
export class DidBaseQueryReq extends $tea.Model {
  // * "thingId"       原始ID
  // * "certText"      证书文本
  // * "certPublicKey"证书公钥
  // * "didPublicKey" DID公钥
  // * "didExtension"  DID扩展，设备/企业组织/仓库/空间的解析同thingsExtraParams
  // * "didUsername"   DID用户名
  // * "ownerDid"      所有者DID
  // * "userDid"       使用者DID
  // * "thingType"     实体类型，设备/企业组织/仓库/空间等
  // * "thingStatus"   实体状态
  // * "thingModelId" 实体物模型类型
  // * "thingAttribute"实体属性
  // * "thingVersion"  实体版本
  // * "spacesAttached"关联空间列表
  // * "thingsAttached"关联实体列表（例：库位关联设备）
  // * "authLevel"     授权等级
  // * "thingServiceEndpoint" 服务列表
  /**
   * @example
   * ["如下1","如下2"]
   */
  dataFilter: string[];
  // 是否从链上查询，从链上查询将返回txHash值
  /**
   * @example
   * false
   */
  onChain: boolean;
  // 需要查询的实体Did列表，同一次查询的Did须为相同类型
  /**
   * @example
   * ["did:iot:xxxx","did:iot:yyyyy"]
   */
  thingsDidList: string[];
  static names(): { [key: string]: string } {
    return {
      dataFilter: 'data_filter',
      onChain: 'on_chain',
      thingsDidList: 'things_did_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      dataFilter: { 'type': 'array', 'itemType': 'string' },
      onChain: 'boolean',
      thingsDidList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备信息
export class DeviceInfos extends $tea.Model {
  // tuid
  /**
   * @example
   * ""
   */
  tuid?: string;
  // 设备状态
  /**
   * @example
   * online
   */
  deviceStatus?: string;
  // ota version
  /**
   * @example
   * ""
   */
  deviceOtaVersion?: string;
  static names(): { [key: string]: string } {
    return {
      tuid: 'tuid',
      deviceStatus: 'device_status',
      deviceOtaVersion: 'device_ota_version',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tuid: 'string',
      deviceStatus: 'string',
      deviceOtaVersion: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 会话内容
export class AiAgentChatHistoryBO extends $tea.Model {
  // 客户端ID
  /**
   * @example
   * 00:ba:cc
   */
  clientId: string;
  // 客户端类型
  /**
   * @example
   * ESP32
   */
  clientType: string;
  // 对话内容
  /**
   * @example
   * ...对话内容
   */
  conversationContent: string;
  // 对话类型
  /**
   * @example
   * request
   */
  conversationType: string;
  // 会话ID
  /**
   * @example
   * 7468486322254688256
   */
  sessionId: string;
  // 对话时间（格式化后的时间）
  /**
   * @example
   * 2026-06-24 21:32:59
   */
  time: string;
  static names(): { [key: string]: string } {
    return {
      clientId: 'client_id',
      clientType: 'client_type',
      conversationContent: 'conversation_content',
      conversationType: 'conversation_type',
      sessionId: 'session_id',
      time: 'time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      clientId: 'string',
      clientType: 'string',
      conversationContent: 'string',
      conversationType: 'string',
      sessionId: 'string',
      time: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租户分页查询结果
export class PermissionedTenantPageResponse extends $tea.Model {
  // 页数
  /**
   * @example
   * 1
   */
  pageIndex: number;
  // 页码
  /**
   * @example
   * 10
   */
  pageSize: number;
  // 总记录数
  /**
   * @example
   * 100
   */
  totalSize: number;
  // 总页数
  /**
   * @example
   * 10
   */
  totalPages: number;
  // 数据
  /**
   * @example
   * {...}
   */
  pageData: PermissionedTenantModel[];
  static names(): { [key: string]: string } {
    return {
      pageIndex: 'page_index',
      pageSize: 'page_size',
      totalSize: 'total_size',
      totalPages: 'total_pages',
      pageData: 'page_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pageIndex: 'number',
      pageSize: 'number',
      totalSize: 'number',
      totalPages: 'number',
      pageData: { 'type': 'array', 'itemType': PermissionedTenantModel },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 任务信息
export class TaskInfo extends $tea.Model {
  // 升级计划Id
  /**
   * @example
   * 234
   */
  planId?: number;
  // 刷库计划步骤id
  /**
   * @example
   * 234
   */
  planStepId?: number;
  // 任务id
  /**
   * @example
   * 234
   */
  taskId?: number;
  // action_id
  /**
   * @example
   * 234
   */
  actionId?: number;
  // 任务类型
  /**
   * @example
   * 升级，溯源
   */
  taskType: string;
  static names(): { [key: string]: string } {
    return {
      planId: 'plan_id',
      planStepId: 'plan_step_id',
      taskId: 'task_id',
      actionId: 'action_id',
      taskType: 'task_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      planId: 'number',
      planStepId: 'number',
      taskId: 'number',
      actionId: 'number',
      taskType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品鉴定返回结果
export class BaiGoodsIdentificationRespData extends $tea.Model {
  // 鉴定结果
  // REAL：鉴定为真
  // FAKE：鉴定为假
  // UNABLE_IDENTIFY：无法鉴定
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  // 整体鉴定分数
  /**
   * @example
   * 0.99
   */
  grade: string;
  // 整体鉴定报告描述
  /**
   * @example
   * AI鉴定成功
   */
  description?: string;
  // 鉴定点鉴定结果列表
  pointIdentificationResults: BaiGoodsPointIdentificationResult[];
  // 鉴定评价
  /**
   * @example
   * 完全同一，趋于同一，和不同一
   */
  appraiseMessage?: string;
  // 用户自定义字符串，系统不做处理，会在响应体中带回
  /**
   * @example
   * state
   */
  outState?: string;
  static names(): { [key: string]: string } {
    return {
      identificationResult: 'identification_result',
      grade: 'grade',
      description: 'description',
      pointIdentificationResults: 'point_identification_results',
      appraiseMessage: 'appraise_message',
      outState: 'out_state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      identificationResult: 'string',
      grade: 'string',
      description: 'string',
      pointIdentificationResults: { 'type': 'array', 'itemType': BaiGoodsPointIdentificationResult },
      appraiseMessage: 'string',
      outState: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iot平台用户信息
// 
export class IotBasicUserInfo extends $tea.Model {
  // 租户ID
  /**
   * @example
   * DWWS2D
   */
  tenant: string;
  // 金融云用户Id
  // 
  /**
   * @example
   * 12321321
   */
  cloudUserId: string;
  // 金融云平台的登录名
  // 
  /**
   * @example
   * xxx@alitest.com
   */
  loginName: string;
  // 权限集合
  permissionList: IotBasicRolePermission[];
  static names(): { [key: string]: string } {
    return {
      tenant: 'tenant',
      cloudUserId: 'cloud_user_id',
      loginName: 'login_name',
      permissionList: 'permission_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenant: 'string',
      cloudUserId: 'string',
      loginName: 'string',
      permissionList: { 'type': 'array', 'itemType': IotBasicRolePermission },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备物模型行程统计信息
export class DeviceTripProperties extends $tea.Model {
  // 上报时间
  /**
   * @example
   * 1765794345159
   */
  reportTime: string;
  // 1
  /**
   * @example
   * 1
   */
  powerStatus: string;
  // 1
  /**
   * @example
   * 1
   */
  enduranceMileage: string;
  // 1
  /**
   * @example
   * 1
   */
  totalMileage: string;
  // 1
  /**
   * @example
   * 1
   */
  speed: string;
  // 1
  /**
   * @example
   * 1
   */
  coord: string;
  // 1
  /**
   * @example
   * 1
   */
  location: string;
  // 1
  /**
   * @example
   * 1
   */
  rein: string;
  // 1
  /**
   * @example
   * 1
   */
  spdBd: string;
  // 1
  /**
   * @example
   * 1
   */
  cs: string;
  // 1
  /**
   * @example
   * 1
   */
  eqst: string;
  static names(): { [key: string]: string } {
    return {
      reportTime: 'report_time',
      powerStatus: 'power_status',
      enduranceMileage: 'endurance_mileage',
      totalMileage: 'total_mileage',
      speed: 'speed',
      coord: 'coord',
      location: 'location',
      rein: 'rein',
      spdBd: 'spd_bd',
      cs: 'cs',
      eqst: 'eqst',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reportTime: 'string',
      powerStatus: 'string',
      enduranceMileage: 'string',
      totalMileage: 'string',
      speed: 'string',
      coord: 'string',
      location: 'string',
      rein: 'string',
      spdBd: 'string',
      cs: 'string',
      eqst: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// ThingModelFeatureResponse
export class ThingModelFeatureResponse extends $tea.Model {
  featureId: string;
  identifier: string;
  name: string;
  eventProperties: string;
  static names(): { [key: string]: string } {
    return {
      featureId: 'feature_id',
      identifier: 'identifier',
      name: 'name',
      eventProperties: 'event_properties',
    };
  }

  static types(): { [key: string]: any } {
    return {
      featureId: 'string',
      identifier: 'string',
      name: 'string',
      eventProperties: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 行程详情
export class TripDetail extends $tea.Model {
  // 行程id
  /**
   * @example
   * T20251210140000001
   */
  tripId: string;
  // 开始时间
  /**
   * @example
   * 1765794345159
   */
  startTime: number;
  // 结束时间
  /**
   * @example
   * 1765794345159
   */
  endTime: number;
  // 行驶里程
  /**
   * @example
   * 36.9
   */
  mileage: string;
  // 单次用时
  /**
   * @example
   * "duration":{ "value":"79", "unit":"h" },
   */
  duration: TripDuration;
  // 最高速度
  /**
   * @example
   * 86
   */
  maxSpeed: string;
  // 平均速度
  /**
   * @example
   * 32
   */
  avgSpeed: string;
  // 开始地址
  /**
   * @example
   * 上海市浦东新区张江高科技园区博云路
   */
  firstAddress: string;
  // 结束地址
  /**
   * @example
   * 上海市浦东新区张江高科技园区博云路
   */
  lastAddress: string;
  // 最开始定位时间
  /**
   * @example
   * 1733841605000
   */
  firstLocationTime: number;
  // 最后结束定位时间
  /**
   * @example
   * 1733845195000
   */
  lastLocationTime: number;
  static names(): { [key: string]: string } {
    return {
      tripId: 'trip_id',
      startTime: 'start_time',
      endTime: 'end_time',
      mileage: 'mileage',
      duration: 'duration',
      maxSpeed: 'max_speed',
      avgSpeed: 'avg_speed',
      firstAddress: 'first_address',
      lastAddress: 'last_address',
      firstLocationTime: 'first_location_time',
      lastLocationTime: 'last_location_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tripId: 'string',
      startTime: 'number',
      endTime: 'number',
      mileage: 'string',
      duration: TripDuration,
      maxSpeed: 'string',
      avgSpeed: 'string',
      firstAddress: 'string',
      lastAddress: 'string',
      firstLocationTime: 'number',
      lastLocationTime: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 通行证批量创建失败列表
export class XrTicketPoolFailList extends $tea.Model {
  // 券名称
  /**
   * @example
   * 券名称
   */
  xrTicketPoolName: string;
  // 资源id
  /**
   * @example
   * 资源id
   */
  resourceId: string;
  // 错误码
  /**
   * @example
   * ok
   */
  errorCode: string;
  // 租户id
  /**
   * @example
   * 租户id
   */
  tenantId: string;
  // 错误信息
  /**
   * @example
   * 错误信息
   */
  errorMsg: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType: string;
  static names(): { [key: string]: string } {
    return {
      xrTicketPoolName: 'xr_ticket_pool_name',
      resourceId: 'resource_id',
      errorCode: 'error_code',
      tenantId: 'tenant_id',
      errorMsg: 'error_msg',
      xrVerificationType: 'xr_verification_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      xrTicketPoolName: 'string',
      resourceId: 'string',
      errorCode: 'string',
      tenantId: 'string',
      errorMsg: 'string',
      xrVerificationType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// BAI提供的OCR接口返回值
export class BaiOcrResponse extends $tea.Model {
  // 返回的结果体
  /**
   * @example
   * {"backResult":{"issue":"XXXX","endDate":"20231010","startDate":"20131010"}}
   */
  data: string;
  static names(): { [key: string]: string } {
    return {
      data: 'data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      data: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 获取设备授权返回信息
export class EmpowerDeviceInfo extends $tea.Model {
  // 设备ID
  /**
   * @example
   * 00000001
   */
  deviceId: string;
  // ACCEPTED(接受)/REVOKED(撤销)
  /**
   * @example
   * ACCEPTED
   */
  authStatus: string;
  // 移除授权时间，毫秒级时间戳
  /**
   * @example
   * 1781690409
   */
  removeTime?: number;
  static names(): { [key: string]: string } {
    return {
      deviceId: 'device_id',
      authStatus: 'auth_status',
      removeTime: 'remove_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceId: 'string',
      authStatus: 'string',
      removeTime: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品模块最新已发布固件包响应
export class IotxLatestPublishedFirmwareResponse extends $tea.Model {
  // 可信产品唯一标识
  /**
   * @example
   * 可信产品唯一标识
   */
  trustProductKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // OTA 模块名称
  /**
   * @example
   * OTA 模块名称
   */
  moduleName?: string;
  // OTA 固件包唯一标识
  /**
   * @example
   * OTA 固件包唯一标识
   */
  firmwareId?: string;
  // OTA 固件包名称
  /**
   * @example
   * OTA 固件包名称
   */
  firmwareName?: string;
  // OTA 固件包下载地址
  /**
   * @example
   * OTA 固件包下载地址
   */
  firmwareUrl?: string;
  // 目标版本号
  /**
   * @example
   * 目标版本号
   */
  destVersion?: string;
  // OTA 固件包内容签名
  /**
   * @example
   * OTA 固件包内容签名
   */
  firmwareSign?: string;
  // 签名算法
  /**
   * @example
   * 签名算法
   */
  signMethod?: string;
  // OTA 固件包描述
  /**
   * @example
   * OTA 固件包描述
   */
  firmwareDesc?: string;
  // 固件包文件大小，单位为字节
  /**
   * @example
   * 固件包文件大小，单位为字节
   */
  firmwareSize?: string;
  // 固件包类型编码
  /**
   * @example
   * 固件包类型编码
   */
  firmwareType?: string;
  // 差分固件源版本号
  /**
   * @example
   * 差分固件源版本号
   */
  srcVersion?: string;
  // 是否需要验证，0 表示不需要，1 表示需要
  /**
   * @example
   * 是否需要验证，0 表示不需要，1 表示需要
   */
  needToVerify?: string;
  // 固件包验证状态编码
  /**
   * @example
   * 固件包验证状态编码
   */
  verifyStatus?: string;
  // 推送给设备的自定义信息
  /**
   * @example
   * 推送给设备的自定义信息
   */
  udi?: string;
  // 发布状态，固定为 1
  /**
   * @example
   * 发布状态，固定为 1
   */
  publishStatus?: string;
  // 固件包支持的升级通道列表
  /**
   * @example
   * undefined
   */
  supportChannels?: string[];
  static names(): { [key: string]: string } {
    return {
      trustProductKey: 'trust_product_key',
      productName: 'product_name',
      moduleName: 'module_name',
      firmwareId: 'firmware_id',
      firmwareName: 'firmware_name',
      firmwareUrl: 'firmware_url',
      destVersion: 'dest_version',
      firmwareSign: 'firmware_sign',
      signMethod: 'sign_method',
      firmwareDesc: 'firmware_desc',
      firmwareSize: 'firmware_size',
      firmwareType: 'firmware_type',
      srcVersion: 'src_version',
      needToVerify: 'need_to_verify',
      verifyStatus: 'verify_status',
      udi: 'udi',
      publishStatus: 'publish_status',
      supportChannels: 'support_channels',
    };
  }

  static types(): { [key: string]: any } {
    return {
      trustProductKey: 'string',
      productName: 'string',
      moduleName: 'string',
      firmwareId: 'string',
      firmwareName: 'string',
      firmwareUrl: 'string',
      destVersion: 'string',
      firmwareSign: 'string',
      signMethod: 'string',
      firmwareDesc: 'string',
      firmwareSize: 'string',
      firmwareType: 'string',
      srcVersion: 'string',
      needToVerify: 'string',
      verifyStatus: 'string',
      udi: 'string',
      publishStatus: 'string',
      supportChannels: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 业务状态信息
export class BizStatusInfoOp extends $tea.Model {
  // 业务状态类型
  /**
   * @example
   * SMART_CAR_KEY
   */
  bizType: string;
  // 业务状态
  /**
   * @example
   * unbound
   */
  bizStatus: string;
  // 时间
  /**
   * @example
   * 2018-10-10 10:10:00
   */
  opTime: string;
  static names(): { [key: string]: string } {
    return {
      bizType: 'biz_type',
      bizStatus: 'biz_status',
      opTime: 'op_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizType: 'string',
      bizStatus: 'string',
      opTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA 任务永久取消结果项
export class IotxOtaTaskPermanentCancelResult extends $tea.Model {
  // 通道
  /**
   * @example
   * EKYT_BLE
   */
  channel?: string;
  // OTA批次id
  /**
   * @example
   * 7d715afe5a374179892078a9a11f16ab
   */
  jobId?: string;
  // OTA任务ID
  /**
   * @example
   * 11117c96d904415fa1570736703d3f0c
   */
  taskId?: string;
  // OTA固件包ID
  /**
   * @example
   * 25c3f69752244678a84f663e4d48a56a
   */
  firmwareId: string;
  // 是否成功
  /**
   * @example
   * true
   */
  success?: boolean;
  // 失败错误码
  /**
   * @example
   * SYSTEM_ERROR
   */
  errorCode?: string;
  // 错误信息
  /**
   * @example
   * 错误信息
   */
  errorMessage?: string;
  static names(): { [key: string]: string } {
    return {
      channel: 'channel',
      jobId: 'job_id',
      taskId: 'task_id',
      firmwareId: 'firmware_id',
      success: 'success',
      errorCode: 'error_code',
      errorMessage: 'error_message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      channel: 'string',
      jobId: 'string',
      taskId: 'string',
      firmwareId: 'string',
      success: 'boolean',
      errorCode: 'string',
      errorMessage: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 轮次模型用量
export class TurnUsage extends $tea.Model {
  // 对话轮次ID
  /**
   * @example
   * 7468486322254688256
   */
  turnId: string;
  // 该轮用量是否完整
  /**
   * @example
   * true
   */
  complete: boolean;
  // 模型调用明细
  /**
   * @example
   * [{},{}]
   */
  modelCalls: TurnModelCallsUsages[];
  static names(): { [key: string]: string } {
    return {
      turnId: 'turn_id',
      complete: 'complete',
      modelCalls: 'model_calls',
    };
  }

  static types(): { [key: string]: any } {
    return {
      turnId: 'string',
      complete: 'boolean',
      modelCalls: { 'type': 'array', 'itemType': TurnModelCallsUsages },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品鉴定点鉴定响应体
export class BaiGoodsPointQueryRespData extends $tea.Model {
  // 识别结果
  // true：识别到鉴定点
  // false：未识别到鉴定点
  /**
   * @example
   * true
   */
  detection: boolean;
  // 鉴定结果
  // REAL：鉴定为真
  // FAKE：鉴定为假
  // UNABLE_IDENTIFY：无法鉴定
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  static names(): { [key: string]: string } {
    return {
      detection: 'detection',
      identificationResult: 'identification_result',
    };
  }

  static types(): { [key: string]: any } {
    return {
      detection: 'boolean',
      identificationResult: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 溯源防伪码质检响应数据
export class BaiQrcodeVerifyRespData extends $tea.Model {
  // 鉴定结果
  // REAL：通过
  // UNABLE_IDENTIFY：无法鉴定
  /**
   * @example
   * REAL
   */
  identificationResult: string;
  // 辅助识别结果码
  /**
   * @example
   * 700
   */
  identificationCode: string;
  // 辅助识别信息
  /**
   * @example
   * 二维码不符合标准
   */
  identificationMessage: string;
  // 无法鉴定时的解决方案
  /**
   * @example
   * 请重新印刷
   */
  unableIdentifySolution: string;
  static names(): { [key: string]: string } {
    return {
      identificationResult: 'identification_result',
      identificationCode: 'identification_code',
      identificationMessage: 'identification_message',
      unableIdentifySolution: 'unable_identify_solution',
    };
  }

  static types(): { [key: string]: any } {
    return {
      identificationResult: 'string',
      identificationCode: 'string',
      identificationMessage: 'string',
      unableIdentifySolution: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 多媒体文件
export class JtMedia extends $tea.Model {
  // 多媒体ID
  /**
   * @example
   * 123
   */
  mediaId: string;
  // 文件名称
  /**
   * @example
   * xxxx.jpg
   */
  name: string;
  // 可访问的url
  /**
   * @example
   * https://oss.com/53/85855.jpg?sign=xxx
   */
  url: string;
  // 上传时间
  /**
   * @example
   * 1687859592688
   */
  gmtCreate: number;
  // 多媒体类型枚举：IMAGE 图像；AUDIO 音频；VIDEO视频； UN_KNOW  未知；
  /**
   * @example
   * IMAGE
   */
  mediaType: string;
  static names(): { [key: string]: string } {
    return {
      mediaId: 'media_id',
      name: 'name',
      url: 'url',
      gmtCreate: 'gmt_create',
      mediaType: 'media_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      mediaId: 'string',
      name: 'string',
      url: 'string',
      gmtCreate: 'number',
      mediaType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 商品鉴定点检测接口响应数据
export class BaiGoodsPointCheckRespData extends $tea.Model {
  // 图片是否有效，无效则需要提示重拍
  /**
   * @example
   * true, false
   */
  valid: boolean;
  static names(): { [key: string]: string } {
    return {
      valid: 'valid',
    };
  }

  static types(): { [key: string]: any } {
    return {
      valid: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 批量定时任务详情
export class TaskDetail extends $tea.Model {
  // 批次id
  /**
   * @example
   * ""
   */
  batchId?: string;
  // tuid
  /**
   * @example
   * ""
   */
  tuid?: string;
  // device_name
  /**
   * @example
   * ""
   */
  deviceName?: string;
  // 状态
  /**
   * @example
   * ""
   */
  status?: string;
  // 调用时间
  /**
   * @example
   * 1765794345159
   */
  invokeTime?: number;
  // 错误信息
  /**
   * @example
   * ""
   */
  errorMsg?: string;
  // 重试次数
  /**
   * @example
   * 1
   */
  retryCount?: number;
  static names(): { [key: string]: string } {
    return {
      batchId: 'batch_id',
      tuid: 'tuid',
      deviceName: 'device_name',
      status: 'status',
      invokeTime: 'invoke_time',
      errorMsg: 'error_msg',
      retryCount: 'retry_count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      batchId: 'string',
      tuid: 'string',
      deviceName: 'string',
      status: 'string',
      invokeTime: 'number',
      errorMsg: 'string',
      retryCount: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// TSM CommonCmd
export class TsmCommonCmd extends $tea.Model {
  // private byte cla;
  /**
   * @example
   * 00
   */
  cla: number;
  //  host challenge data.
  /**
   * @example
   * [0,0]
   */
  data: number[];
  // private byte ins;
  /**
   * @example
   * 00
   */
  ins: number;
  //  private byte lc;
  /**
   * @example
   * lc
   */
  lc: number;
  // private byte le = (byte) 0x00;
  /**
   * @example
   * 0
   */
  le?: number;
  // private Boolean needSecurityHandle = Boolean.TRUE;
  /**
   * @example
   * true, false
   */
  needSecurityHandle?: boolean;
  // private byte p1;
  /**
   * @example
   * 00
   */
  p1: number;
  // private byte p2 = (byte) 0x00;
  /**
   * @example
   * 00
   */
  p2: number;
  static names(): { [key: string]: string } {
    return {
      cla: 'cla',
      data: 'data',
      ins: 'ins',
      lc: 'lc',
      le: 'le',
      needSecurityHandle: 'need_security_handle',
      p1: 'p1',
      p2: 'p2',
    };
  }

  static types(): { [key: string]: any } {
    return {
      cla: 'number',
      data: { 'type': 'array', 'itemType': 'number' },
      ins: 'number',
      lc: 'number',
      le: 'number',
      needSecurityHandle: 'boolean',
      p1: 'number',
      p2: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// xr通行证批量创建请求
export class XrTicketPoolBatchReq extends $tea.Model {
  // 资源id
  /**
   * @example
   * 资源id
   */
  resourceId: string;
  // 通行证有效期
  /**
   * @example
   * 通行证有效期
   */
  validTime: string;
  // 体验时长
  /**
   * @example
   * 60(单位分)
   */
  testTime: number;
  // vr设备集合
  /**
   * @example
   * json或数组
   */
  xrApps?: string;
  // 券池最大出票数
  /**
   * @example
   * 100
   */
  maxPoolCount: number;
  // 通行证名称
  /**
   * @example
   * 通行证名称
   */
  xrTicketPoolName: string;
  // 核销类型
  /**
   * @example
   * XR_DEVICE
   */
  xrVerificationType: string;
  static names(): { [key: string]: string } {
    return {
      resourceId: 'resource_id',
      validTime: 'valid_time',
      testTime: 'test_time',
      xrApps: 'xr_apps',
      maxPoolCount: 'max_pool_count',
      xrTicketPoolName: 'xr_ticket_pool_name',
      xrVerificationType: 'xr_verification_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      resourceId: 'string',
      validTime: 'string',
      testTime: 'number',
      xrApps: 'string',
      maxPoolCount: 'number',
      xrTicketPoolName: 'string',
      xrVerificationType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备管控 失败对象
export class DeviceControlFail extends $tea.Model {
  // 设备did
  /**
   * @example
   * 123
   */
  deviceDid: string;
  // 操作失败code
  /**
   * @example
   * bad_param
   */
  code: string;
  // 操作失败信息
  /**
   * @example
   * 参数错误
   */
  message: string;
  static names(): { [key: string]: string } {
    return {
      deviceDid: 'device_did',
      code: 'code',
      message: 'message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceDid: 'string',
      code: 'string',
      message: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品级 OTA 连续推送策略响应
export class ContinuousOtaPolicyResponse extends $tea.Model {
  // 策略所属租户 ID
  /**
   * @example
   * 策略所属租户 ID
   */
  tenantId?: string;
  // 策略所属产品可信标识
  /**
   * @example
   * 策略所属产品可信标识
   */
  trustProductKey?: string;
  // 产品策略主键
  /**
   * @example
   * 产品策略主键
   */
  policyId?: string;
  // 产品下规则集合版本
  /**
   * @example
   * 产品下规则集合版本
   */
  rulesVersion?: string;
  // 产品全局白名单版本
  /**
   * @example
   * 产品全局白名单版本
   */
  whitelistVersion?: string;
  // 当前有效白名单成员数量
  /**
   * @example
   * 当前有效白名单成员数量
   */
  whitelistCount?: string;
  // 当前产品配置是否允许整体删除
  /**
   * @example
   * true
   */
  deletable?: boolean;
  // 当前产品配置不可删除的稳定原因编码集合
  /**
   * @example
   * undefined
   */
  deleteBlockedReasons?: string[];
  // 产品当前生效的连续推送规则集合
  /**
   * @example
   * undefined
   */
  rules?: ContinuousOtaRuleResponse[];
  static names(): { [key: string]: string } {
    return {
      tenantId: 'tenant_id',
      trustProductKey: 'trust_product_key',
      policyId: 'policy_id',
      rulesVersion: 'rules_version',
      whitelistVersion: 'whitelist_version',
      whitelistCount: 'whitelist_count',
      deletable: 'deletable',
      deleteBlockedReasons: 'delete_blocked_reasons',
      rules: 'rules',
    };
  }

  static types(): { [key: string]: any } {
    return {
      tenantId: 'string',
      trustProductKey: 'string',
      policyId: 'string',
      rulesVersion: 'string',
      whitelistVersion: 'string',
      whitelistCount: 'string',
      deletable: 'boolean',
      deleteBlockedReasons: { 'type': 'array', 'itemType': 'string' },
      rules: { 'type': 'array', 'itemType': ContinuousOtaRuleResponse },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// kyt 凭证申请参数
export class KytApplyParams extends $tea.Model {
  // 设备类型
  /**
   * @example
   * tw_car
   */
  deviceType?: string;
  // 凭证类型
  /**
   * @example
   * mcu_dk_cred
   */
  credType?: string;
  // 品牌
  /**
   * @example
   * JL
   */
  brandId: string;
  // 凭证内容
  /**
   * @example
   * []
   */
  generateCode?: string;
  // 协议类型
  /**
   * @example
   * ble
   */
  protocolType: string;
  // 无感参数
  /**
   * @example
   * 1
   */
  keyLess: string;
  // mac
  /**
   * @example
   * F8:5F:56:F6:05:BC
   */
  mac: string;
  // ble_name
  /**
   * @example
   * ble_
   */
  bleName: string;
  // 通道
  /**
   * @example
   * DT
   */
  channel?: string;
  static names(): { [key: string]: string } {
    return {
      deviceType: 'device_type',
      credType: 'cred_type',
      brandId: 'brand_id',
      generateCode: 'generate_code',
      protocolType: 'protocol_type',
      keyLess: 'key_less',
      mac: 'mac',
      bleName: 'ble_name',
      channel: 'channel',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceType: 'string',
      credType: 'string',
      brandId: 'string',
      generateCode: 'string',
      protocolType: 'string',
      keyLess: 'string',
      mac: 'string',
      bleName: 'string',
      channel: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链证据基本组成结构体
export class EvidenceBaseModel extends $tea.Model {
  // 业务数据
  /**
   * @example
   * [{"content":"{业务数据}","label":"CRYPTO","timestamp":0}]
   */
  bizData?: string;
  // 证据哈希值
  /**
   * @example
   * "证据哈希值"
   */
  hash?: string;
  // 证据附属信息字段
  /**
   * @example
   * "证据附属信息"
   */
  metaJson?: string;
  static names(): { [key: string]: string } {
    return {
      bizData: 'biz_data',
      hash: 'hash',
      metaJson: 'meta_json',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizData: 'string',
      hash: 'string',
      metaJson: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 行程统计详情
export class TripTraceView extends $tea.Model {
  // 开始时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  beginTime: string;
  // 结束时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  endTime: string;
  // 平均速度
  avgSpeed: number;
  // 最大速度
  maxSpeed: number;
  // 最后定位时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  lastLocationTime: string;
  // 最后定位地址
  /**
   * @example
   * 河南省郑州市
   */
  lastLocation: string;
  static names(): { [key: string]: string } {
    return {
      beginTime: 'begin_time',
      endTime: 'end_time',
      avgSpeed: 'avg_speed',
      maxSpeed: 'max_speed',
      lastLocationTime: 'last_location_time',
      lastLocation: 'last_location',
    };
  }

  static types(): { [key: string]: any } {
    return {
      beginTime: 'string',
      endTime: 'string',
      avgSpeed: 'number',
      maxSpeed: 'number',
      lastLocationTime: 'string',
      lastLocation: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备定位信息
export class DeviceLocator extends $tea.Model {
  // 设备唯一标识定位方式：TUID / TRUST_DEVICE_ID / TRUST_PRODUCT_DEVICE
  /**
   * @example
   * TUID
   */
  locatorType: string;
  // EKYT 全局唯一设备 ID
  /**
   * @example
   * FF9999995FF1020260610262F9D641B9
   */
  tuid?: string;
  // 可信物联设备唯一标识
  /**
   * @example
   * device_7470008018051342336
   */
  trustDeviceId?: string;
  // 可信物联产品唯一标识
  /**
   * @example
   * 5C7ku13XSCK1a7AKzR
   */
  trustProductKey?: string;
  // 设备名称
  /**
   * @example
   * 863091061327685
   */
  deviceName?: string;
  static names(): { [key: string]: string } {
    return {
      locatorType: 'locator_type',
      tuid: 'tuid',
      trustDeviceId: 'trust_device_id',
      trustProductKey: 'trust_product_key',
      deviceName: 'device_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      locatorType: 'string',
      tuid: 'string',
      trustDeviceId: 'string',
      trustProductKey: 'string',
      deviceName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 二维码识别响应结构体
export class BaiQrcodeParseRespData extends $tea.Model {
  // 二维码内容
  /**
   * @example
   * 1234567890
   */
  codeValue: string[];
  static names(): { [key: string]: string } {
    return {
      codeValue: 'code_value',
    };
  }

  static types(): { [key: string]: any } {
    return {
      codeValue: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// License信息（I-0133）
export class OpenApiLicenseItem extends $tea.Model {
  // 仅认证租户可见，不记日志
  /**
   * @example
   * undefined
   */
  licenseCode: string;
  // 枚举:INACTIVE,ACTIVE,EXPIRED
  /**
   * @example
   * undefined
   */
  activationState: string;
  /**
   * @example
   * undefined
   */
  deviceId: string;
  // 枚举:AGENT_REQUEST
  /**
   * @example
   * undefined
   */
  resourceType: string;
  // 枚举:QUOTA_POINT
  /**
   * @example
   * undefined
   */
  unit: string;
  /**
   * @example
   * undefined
   */
  used: number;
  // total-used，保留负值
  /**
   * @example
   * undefined
   */
  remaining: number;
  static names(): { [key: string]: string } {
    return {
      licenseCode: 'license_code',
      activationState: 'activation_state',
      deviceId: 'device_id',
      resourceType: 'resource_type',
      unit: 'unit',
      used: 'used',
      remaining: 'remaining',
    };
  }

  static types(): { [key: string]: any } {
    return {
      licenseCode: 'string',
      activationState: 'string',
      deviceId: 'string',
      resourceType: 'string',
      unit: 'string',
      used: 'number',
      remaining: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品已绑定插件（I-0133）
export class OpenApiBoundPluginInfo extends $tea.Model {
  /**
   * @example
   * id_example
   */
  pluginId: string;
  // 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
  /**
   * @example
   * undefined
   */
  type: string;
  // 枚举:OFFICIAL,CUSTOM
  /**
   * @example
   * undefined
   */
  provider: string;
  /**
   * @example
   * 测试产品
   */
  name: string;
  /**
   * @example
   * 示例说明
   */
  purpose: string;
  // 插件公开参数JSON Schema，不含Header值；JSON对象字符串
  /**
   * @example
   * undefined
   */
  parameterDefinitions?: string;
  // 枚举:BOUND,PENDING
  /**
   * @example
   * undefined
   */
  state?: string;
  // 枚举:NEXT_INTERACTION
  /**
   * @example
   * undefined
   */
  effectiveFor?: string;
  static names(): { [key: string]: string } {
    return {
      pluginId: 'plugin_id',
      type: 'type',
      provider: 'provider',
      name: 'name',
      purpose: 'purpose',
      parameterDefinitions: 'parameter_definitions',
      state: 'state',
      effectiveFor: 'effective_for',
    };
  }

  static types(): { [key: string]: any } {
    return {
      pluginId: 'string',
      type: 'string',
      provider: 'string',
      name: 'string',
      purpose: 'string',
      parameterDefinitions: 'string',
      state: 'string',
      effectiveFor: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 标签流转上链返回txHash
export class LabelChainResult extends $tea.Model {
  // 标签ID
  /**
   * @example
   * 86F000001A51C02000000010
   */
  labelId: string;
  // 业务资产ID，接入方自行定义
  /**
   * @example
   * XXX
   */
  assetId?: string;
  // 标签最近一次上链的txHash
  /**
   * @example
   * 855e7ba37a0f227e384691e250f90bb2240adf11839016cf08506c9aa5c11cef
   */
  txHash: string;
  // 错误码
  /**
   * @example
   * XXXX
   */
  errorCode?: string;
  // 错误信息
  /**
   * @example
   * xxxxx
   */
  errorMsg: string;
  static names(): { [key: string]: string } {
    return {
      labelId: 'label_id',
      assetId: 'asset_id',
      txHash: 'tx_hash',
      errorCode: 'error_code',
      errorMsg: 'error_msg',
    };
  }

  static types(): { [key: string]: any } {
    return {
      labelId: 'string',
      assetId: 'string',
      txHash: 'string',
      errorCode: 'string',
      errorMsg: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 可选音色项（I-0133）
export class OpenApiVoiceInfo extends $tea.Model {
  /**
   * @example
   * undefined
   */
  voiceId: string;
  /**
   * @example
   * undefined
   */
  name: string;
  /**
   * @example
   * undefined
   */
  languages: string[];
  // 由实际TTS适配器能力产生；不支持的显式参数拒绝，不接受后静默丢弃；枚举:speed,pitch,volume
  /**
   * @example
   * undefined
   */
  supportedFields: string[];
  static names(): { [key: string]: string } {
    return {
      voiceId: 'voice_id',
      name: 'name',
      languages: 'languages',
      supportedFields: 'supported_fields',
    };
  }

  static types(): { [key: string]: any } {
    return {
      voiceId: 'string',
      name: 'string',
      languages: { 'type': 'array', 'itemType': 'string' },
      supportedFields: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 电脑型号信息
export class ComputerInfo extends $tea.Model {
  // 颜色
  /**
   * @example
   * 红色
   */
  colour?: string;
  // 色值
  /**
   * @example
   * #BA0F2F
   */
  colourNumber?: string;
  // 电脑型号
  /**
   * @example
   * X100
   */
  computerModel?: string;
  // 配置参数
  /**
   * @example
   * {""}
   */
  configParam?: string;
  // 显卡
  /**
   * @example
   * GTX3080
   */
  videoCard?: string;
  // 屏幕
  /**
   * @example
   * 27
   */
  screenSize?: string;
  // 电脑CPU
  /**
   * @example
   * i9
   */
  cpu: string;
  // 电脑内存
  /**
   * @example
   * 16GB
   */
  memory: string;
  // 电脑硬盘
  /**
   * @example
   * 500GB
   */
  diskSize: string;
  static names(): { [key: string]: string } {
    return {
      colour: 'colour',
      colourNumber: 'colour_number',
      computerModel: 'computer_model',
      configParam: 'config_param',
      videoCard: 'video_card',
      screenSize: 'screen_size',
      cpu: 'cpu',
      memory: 'memory',
      diskSize: 'disk_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      colour: 'string',
      colourNumber: 'string',
      computerModel: 'string',
      configParam: 'string',
      videoCard: 'string',
      screenSize: 'string',
      cpu: 'string',
      memory: 'string',
      diskSize: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// AI商品鉴定请求信息
export class BaiGoodsComparisonReqData extends $tea.Model {
  // 品类
  /**
   * @example
   * 奢侈品
   */
  category: string;
  // 品牌
  /**
   * @example
   * GUCCI
   */
  brand: string;
  // 款式
  /**
   * @example
   * Gucci Diana
   */
  style: string;
  // 商品鉴定点列表
  goodsPoints: BaiGoodsPoint[];
  // 用户自定义字符串，系统不做处理，会在响应体中带回
  /**
   * @example
   * state
   */
  outState?: string;
  static names(): { [key: string]: string } {
    return {
      category: 'category',
      brand: 'brand',
      style: 'style',
      goodsPoints: 'goods_points',
      outState: 'out_state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      category: 'string',
      brand: 'string',
      style: 'string',
      goodsPoints: { 'type': 'array', 'itemType': BaiGoodsPoint },
      outState: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic设备模型属性失败结果
export class IotbasicDeviceModelAttributeFailInfo extends $tea.Model {
  // 型号
  /**
   * @example
   * A2
   */
  modelValue: string;
  // 规格列表 为空表示使用标准规格
  specsList?: string[];
  // 失败code
  /**
   * @example
   * code
   */
  errorCode: string;
  // 失败消息
  /**
   * @example
   * message
   */
  errorMessage: string;
  static names(): { [key: string]: string } {
    return {
      modelValue: 'model_value',
      specsList: 'specs_list',
      errorCode: 'error_code',
      errorMessage: 'error_message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      modelValue: 'string',
      specsList: { 'type': 'array', 'itemType': 'string' },
      errorCode: 'string',
      errorMessage: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 收集数据返回的上链结果
export class SendCollectorResult extends $tea.Model {
  // 数据的链上哈希
  /**
   * @example
   * 2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2
   */
  txHash: string;
  // 原入参的数组索引
  /**
   * @example
   * 0
   */
  originalIndex: number;
  // 失败数据对应的异常码，成功时该字段为空
  /**
   * @example
   * params.invalid
   */
  errorCode?: string;
  // 异常信息
  /**
   * @example
   * 可信设备与DEVICE-ID不匹配
   */
  errorMsg?: string;
  // 返回的扩展信息
  /**
   * @example
   * {"assetId":"Q02GYQGAY5","labelId":"86F000001A51A01000003836"}
   */
  extraInfo?: string;
  static names(): { [key: string]: string } {
    return {
      txHash: 'tx_hash',
      originalIndex: 'original_index',
      errorCode: 'error_code',
      errorMsg: 'error_msg',
      extraInfo: 'extra_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      txHash: 'string',
      originalIndex: 'number',
      errorCode: 'string',
      errorMsg: 'string',
      extraInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 指纹图片入库是否成功
export class GoodsDigitalFingerprintRegisterResultData extends $tea.Model {
  // 指纹图片入库是否成功
  /**
   * @example
   * true
   */
  success: boolean;
  // 失败原因
  /**
   * @example
   * describe
   */
  describe?: string;
  static names(): { [key: string]: string } {
    return {
      success: 'success',
      describe: 'describe',
    };
  }

  static types(): { [key: string]: any } {
    return {
      success: 'boolean',
      describe: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 会话信息列表
export class SessionInfo extends $tea.Model {
  // 会话名称
  /**
   * @example
   * undefined
   */
  sessionName: string;
  // 会话id
  /**
   * @example
   * undefined
   */
  sessionId: string;
  static names(): { [key: string]: string } {
    return {
      sessionName: 'session_name',
      sessionId: 'session_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      sessionName: 'string',
      sessionId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 租户项目创建请求结构体模型
export class TenantProjectCreateReq extends $tea.Model {
  // 业务类型，默认空
  /**
   * @example
   * null
   */
  bizType?: string;
  // 可选的，项目关联的区块链类型，1/2/3代表存证/合约等类型
  /**
   * @example
   * 1
   */
  blockchainType?: number;
  // 可选的，项目关联的区块链uid
  /**
   * @example
   * 1111111
   */
  blockchainUid?: string;
  // 租户下唯一项目名称，用以标识项目聚合的存证等信息
  /**
   * @example
   * "唯一项目名称"
   */
  projectName: string;
  static names(): { [key: string]: string } {
    return {
      bizType: 'biz_type',
      blockchainType: 'blockchain_type',
      blockchainUid: 'blockchain_uid',
      projectName: 'project_name',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizType: 'string',
      blockchainType: 'number',
      blockchainUid: 'string',
      projectName: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 收集标签数据
export class CollectLabelContent extends $tea.Model {
  // 链上设备ID
  /**
   * @example
   * XXXXX
   */
  chainDeviceId: string;
  // 1.设备端上报数据内容  
  // 2.与设备上报的数据一致，服务端不可修改
  // 3.解析后需与DataModel匹配 
  // 4.映射 Label 对象结构化存储
  // 5.转为JSON后如果是JSONObject 映射单个 Label
  // 6.转为JSON后如果是JSONArray 映射多个 Label
  /**
   * @example
   * XXXXX
   */
  content: string;
  // content的签名
  // 与设备上报的签名保持一致，服务端不可修改
  /**
   * @example
   * XXXXX
   */
  signature: string;
  // 未经设备签名的附加数据JSON String
  // 注意：如果 content 批量解析 ，extraData也会批量复制融入解析后的content
  /**
   * @example
   * XXXXX
   */
  extraData?: string;
  static names(): { [key: string]: string } {
    return {
      chainDeviceId: 'chain_device_id',
      content: 'content',
      signature: 'signature',
      extraData: 'extra_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      chainDeviceId: 'string',
      content: 'string',
      signature: 'string',
      extraData: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

//  Session 视图对象
export class AgentSessionVO extends $tea.Model {
  // 会话ID
  /**
   * @example
   * 7468486322254688256
   */
  sessionId: string;
  // 用户ID
  /**
   * @example
   * 7468486322254688256
   */
  userId: string;
  // 会话创建时间
  /**
   * @example
   * 2026-06-24 21:32:59
   */
  gmtCreate: string;
  // 会话修改时间
  /**
   * @example
   * 2026-06-24 21:32:59
   */
  gmtModified: string;
  // 会话名称；会话进行中尚未命名时返回"当前会话"
  /**
   * @example
   * 今天天气怎么样
   */
  sessionName?: string;
  // 会话主题，可能为空
  /**
   * @example
   * 天气
   */
  topic?: string;
  static names(): { [key: string]: string } {
    return {
      sessionId: 'session_id',
      userId: 'user_id',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      sessionName: 'session_name',
      topic: 'topic',
    };
  }

  static types(): { [key: string]: any } {
    return {
      sessionId: 'string',
      userId: 'string',
      gmtCreate: 'string',
      gmtModified: 'string',
      sessionName: 'string',
      topic: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 数据上链成功结果数据
export class DeviceCollectResult extends $tea.Model {
  // 上链数据采集ID
  /**
   * @example
   * j8o12u38
   */
  collectId: string;
  // 上链id
  /**
   * @example
   * auit98
   */
  antchainId?: string;
  static names(): { [key: string]: string } {
    return {
      collectId: 'collect_id',
      antchainId: 'antchain_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      collectId: 'string',
      antchainId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 音频规格
export class AudioSpec extends $tea.Model {
  // 容器，如 WAV
  /**
   * @example
   * WAV
   */
  container: string;
  // 编码，如 PCM_S16LE
  /**
   * @example
   * PCM_S16LE
   */
  codec: string;
  // 采样率，单位 Hz，如 16000
  /**
   * @example
   * 16000
   */
  sampleRate: number;
  // 声道数，如 1
  /**
   * @example
   * 1
   */
  channels: number;
  static names(): { [key: string]: string } {
    return {
      container: 'container',
      codec: 'codec',
      sampleRate: 'sample_rate',
      channels: 'channels',
    };
  }

  static types(): { [key: string]: any } {
    return {
      container: 'string',
      codec: 'string',
      sampleRate: 'number',
      channels: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 代扣服务返回对象
export class AntdigitalWithHoldResponse extends $tea.Model {
  // 网关返回码
  /**
   * @example
   * 10000
   */
  code: string;
  // 网关返回码描述
  /**
   * @example
   * Business Failed
   */
  msg: string;
  // 务返回码
  /**
   * @example
   * ACQ.TRADE_HAS_SUCCESS
   */
  subCode: string;
  // 业务返回码描述
  /**
   * @example
   * 交易已被支付
   */
  subMsg: string;
  // 结果返回内容
  /**
   * @example
   * {__}
   */
  data?: string;
  // 响应签名
  /**
   * @example
   * DZXh8eeTuAHoYE3w1J+POiPhfDxOYBfUNn1lkeT/V7P4zJdyojWEa6IZs6Hz0yDW5Cp/viufUb5I0/V5WENS3OYR8zRedqo6D+fUTdLHdc+EFyCkiQhBxIzgngPdPdfp1PIS7BdhhzrsZHbRqb7o4k3Dxc+AAnFauu4V6Zdwczo=
   */
  signature: string;
  static names(): { [key: string]: string } {
    return {
      code: 'code',
      msg: 'msg',
      subCode: 'sub_code',
      subMsg: 'sub_msg',
      data: 'data',
      signature: 'signature',
    };
  }

  static types(): { [key: string]: any } {
    return {
      code: 'string',
      msg: 'string',
      subCode: 'string',
      subMsg: 'string',
      data: 'string',
      signature: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 上链数据结果集
export class ChainModelResult extends $tea.Model {
  // 所属业务
  /**
   * @example
   * XR_LEASE
   */
  bizScene: string;
  // 资产类型
  /**
   * @example
   * LOCK_RECORD
   */
  dataScene: string;
  // 资产id
  /**
   * @example
   * 资产id
   */
  assetId: string;
  // 资产数据内容json
  /**
   * @example
   * {}
   */
  assetData: string;
  // 租户id
  /**
   * @example
   * SDFJAG
   */
  tenantId: string;
  // 上链时间
  /**
   * @example
   * 2022-10-02 09:10:09
   */
  txTime: string;
  // 业务ID
  /**
   * @example
   * 业务ID
   */
  businessId: string;
  // 上链id
  /**
   * @example
   * 123
   */
  antchainId: string;
  static names(): { [key: string]: string } {
    return {
      bizScene: 'biz_scene',
      dataScene: 'data_scene',
      assetId: 'asset_id',
      assetData: 'asset_data',
      tenantId: 'tenant_id',
      txTime: 'tx_time',
      businessId: 'business_id',
      antchainId: 'antchain_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      bizScene: 'string',
      dataScene: 'string',
      assetId: 'string',
      assetData: 'string',
      tenantId: 'string',
      txTime: 'string',
      businessId: 'string',
      antchainId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 空间实体身份附加参数请求结构体，应用在注册/更新API的ThingExtraParams
export class SpaceRegisterReqModel extends $tea.Model {
  // 面积 平方米单位*1e4	
  /**
   * @example
   * 10000
   */
  area?: number;
  // 自定义业务类型，例如选择：危险品/非危险品/食品
  /**
   * @example
   * "biz_type"
   */
  bizType?: string;
  // 海拔 米单位*1e2
  /**
   * @example
   * 0
   */
  elevation?: number;
  // 高度 米单位*1e2	
  /**
   * @example
   * 123
   */
  height?: number;
  // 纬度 度数单位*1e9	
  /**
   * @example
   * 0
   */
  latitude?: number;
  // 经度 度数单位*1e9	
  /**
   * @example
   * 35000000000
   */
  longitude?: number;
  // 自定义其他字段
  /**
   * @example
   * "自定义"
   */
  otherInfo?: string;
  // 父类型，在业务中自定义关联，例如仓位的父节点是仓库
  /**
   * @example
   * “did:iot:xxxx”
   */
  parentDid?: string;
  // 可填入符合w3c did定义的服务节点
  /**
   * @example
   * "xxxx"
   */
  serviceEndpoint?: string;
  // 空间状态，自定义	
  /**
   * @example
   * "IN_USE"
   */
  status?: string;
  // 空间类型，例如冷藏/冷冻/通道/平面/立体	
  /**
   * @example
   * “平面“
   */
  type?: string;
  static names(): { [key: string]: string } {
    return {
      area: 'area',
      bizType: 'biz_type',
      elevation: 'elevation',
      height: 'height',
      latitude: 'latitude',
      longitude: 'longitude',
      otherInfo: 'other_info',
      parentDid: 'parent_did',
      serviceEndpoint: 'service_endpoint',
      status: 'status',
      type: 'type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      area: 'number',
      bizType: 'string',
      elevation: 'number',
      height: 'number',
      latitude: 'number',
      longitude: 'number',
      otherInfo: 'string',
      parentDid: 'string',
      serviceEndpoint: 'string',
      status: 'string',
      type: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 外围设备信息
export class Peripheral extends $tea.Model {
  // 外围设备Id
  /**
   * @example
   * 123
   */
  peripheralId: string;
  // 数据模型id
  // 
  /**
   * @example
   * 123456
   */
  peripheralDataModelId: string;
  // 场景码
  // 
  /**
   * @example
   * scene1
   */
  scene: string;
  // 外围设备名称
  // 
  /**
   * @example
   * 锂电池1 
   */
  peripheralName?: string;
  // 厂商名称
  // 
  /**
   * @example
   * 宁德时代1
   */
  corpName?: string;
  // 链上外围设备Id
  // 
  /**
   * @example
   * 123123
   */
  chainPeripheralId: string;
  // 链上哈希
  /**
   * @example
   * txhash123
   */
  txHash: string;
  // 上链时间
  /**
   * @example
   * 1605076751000
   */
  txTime: number;
  // 设备类型编码，必填，对应资管平台中的设备类型 
  // 
  // 枚举值：
  // 
  // 车辆 1000 
  // 车辆 四轮车 1001 
  // 车辆 四轮车 纯电四轮车 1002 
  // 车辆 四轮车 混动四轮车 1003 
  // 车辆 四轮车 燃油四轮车 1004 
  // 车辆 两轮车 1011 
  // 车辆 两轮车 两轮单车 1012 
  // 车辆 两轮车 两轮助力车 1013 
  // 
  // 换电柜 2000 
  // 换电柜 二轮车换电柜 2001 
  // 
  // 电池 3000 
  // 电池 磷酸铁电池 3001 
  // 电池 三元锂电池 3002 
  // 
  // 回收设备 4000 
  // 
  // 垃圾分类回收 4001 
  // 
  // 洗车机 5000
  /**
   * @example
   * 3000
   */
  deviceTypeCode: number;
  // 单价，单位分
  /**
   * @example
   * 1000
   */
  initialPrice: number;
  // 出厂时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  factoryTime: string;
  // 投放时间
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  releaseTime: string;
  static names(): { [key: string]: string } {
    return {
      peripheralId: 'peripheral_id',
      peripheralDataModelId: 'peripheral_data_model_id',
      scene: 'scene',
      peripheralName: 'peripheral_name',
      corpName: 'corp_name',
      chainPeripheralId: 'chain_peripheral_id',
      txHash: 'tx_hash',
      txTime: 'tx_time',
      deviceTypeCode: 'device_type_code',
      initialPrice: 'initial_price',
      factoryTime: 'factory_time',
      releaseTime: 'release_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      peripheralId: 'string',
      peripheralDataModelId: 'string',
      scene: 'string',
      peripheralName: 'string',
      corpName: 'string',
      chainPeripheralId: 'string',
      txHash: 'string',
      txTime: 'number',
      deviceTypeCode: 'number',
      initialPrice: 'number',
      factoryTime: 'string',
      releaseTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 订单计费数据
export class OrderPushInfo extends $tea.Model {
  // 订单号
  /**
   * @example
   * 208395
   */
  orderId: string;
  // 时间戳，取订单上链timestamp字段
  /**
   * @example
   * 1665490037182
   */
  orderCollectTime: string;
  // 订单总金额
  /**
   * @example
   * 12000.37
   */
  totalAmount: string;
  // 租户id
  /**
   * @example
   * 1
   */
  tenantId: string;
  static names(): { [key: string]: string } {
    return {
      orderId: 'order_id',
      orderCollectTime: 'order_collect_time',
      totalAmount: 'total_amount',
      tenantId: 'tenant_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      orderId: 'string',
      orderCollectTime: 'string',
      totalAmount: 'string',
      tenantId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 订单同步成功列表
export class DeviceOrderResult extends $tea.Model {
  // 上链id
  /**
   * @example
   * amdfgs
   */
  antchainId: string;
  // 订单id
  /**
   * @example
   * 34
   */
  orderId: string;
  static names(): { [key: string]: string } {
    return {
      antchainId: 'antchain_id',
      orderId: 'order_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      antchainId: 'string',
      orderId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 物模型事件VO
export class ThingModelEventVO extends $tea.Model {
  // 名称
  /**
   * @example
   * 设备状态数据
   */
  name: string;
  // 物模型功能Id
  /**
   * @example
   * 7067312861108285440
   */
  featureId: string;
  // 业务标识
  /**
   * @example
   * LOCATION
   */
  bizType: string;
  // 事件属性列表
  /**
   * @example
   * [...]
   */
  eventProperties: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      featureId: 'feature_id',
      bizType: 'biz_type',
      eventProperties: 'event_properties',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      featureId: 'string',
      bizType: 'string',
      eventProperties: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备注册结果对象
export class IotBasicDeviceRegisterResult extends $tea.Model {
  // 设备did
  /**
   * @example
   * did:private:12dsadadadf
   */
  deviceDid: string;
  // 设备密钥
  /**
   * @example
   * 12321321
   */
  privateKey: string;
  // 设备名称
  /**
   * @example
   * test
   */
  deviceName: string;
  // 设备sn
  /**
   * @example
   * 12321321
   */
  deviceSn: string;
  // 设备认证密钥密文，需要下发安全认证SDK完成设备激活
  /**
   * @example
   * 123
   */
  secKey?: string;
  // 设备认证密钥状态
  /**
   * @example
   * servicing
   */
  serviceStatus?: string;
  static names(): { [key: string]: string } {
    return {
      deviceDid: 'device_did',
      privateKey: 'private_key',
      deviceName: 'device_name',
      deviceSn: 'device_sn',
      secKey: 'sec_key',
      serviceStatus: 'service_status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deviceDid: 'string',
      privateKey: 'string',
      deviceName: 'string',
      deviceSn: 'string',
      secKey: 'string',
      serviceStatus: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 智能体云音乐歌曲
export class AgentMusicSong extends $tea.Model {
  // 歌曲 ID
  /**
   * @example
   * id123456
   */
  songId?: string;
  // 歌名
  /**
   * @example
   * 三只松鼠
   */
  songName?: string;
  // 歌手（多歌手用 / 分隔）
  /**
   * @example
   * 林君杰/周伦
   */
  artistName?: string;
  // 时长(ms)
  /**
   * @example
   * 208888
   */
  duration?: number;
  // 是否已添加红心
  /**
   * @example
   * true
   */
  isLiked?: boolean;
  // 播放标记，取值范围：0=可播放 / 1=不可播放
  /**
   * @example
   * 0
   */
  playFlag?: number;
  // VIP 播放标记，取值范围：0=免费（非 VIP 限制） / 1=VIP 专享
  /**
   * @example
   * 0
   */
  vipPlayFlag?: number;
  // VIP 标记（0=否，1=是）
  /**
   * @example
   * 0
   */
  vipFlag?: number;
  // 收费类型，取值范围：0=免费 / 1=VIP / 4=付费专辑 / 8=低质量免费
  /**
   * @example
   * 0
   */
  songFee?: number;
  // 封面 URL
  /**
   * @example
   * http://p2.music.126.net/t8H-_P4uF567.jpg
   */
  coverImgUrl?: string;
  // 可用音质 code 列表，取值范围：vividMusic=Audio Vivid / dolbyMusic=杜比 / skMusic=沉浸环绕声 / jyMasterMusic=超清母带 / jyEffectMusic=高清臻音 / hrMusic=Hi-Res / sqMusic=无损 / hmusic=极高 / mmusic=较高 / lmusic=标准
  /**
   * @example
   * ["dolbyMusic","hrMusic"]
   */
  qualities?: string[];
  static names(): { [key: string]: string } {
    return {
      songId: 'song_id',
      songName: 'song_name',
      artistName: 'artist_name',
      duration: 'duration',
      isLiked: 'is_liked',
      playFlag: 'play_flag',
      vipPlayFlag: 'vip_play_flag',
      vipFlag: 'vip_flag',
      songFee: 'song_fee',
      coverImgUrl: 'cover_img_url',
      qualities: 'qualities',
    };
  }

  static types(): { [key: string]: any } {
    return {
      songId: 'string',
      songName: 'string',
      artistName: 'string',
      duration: 'number',
      isLiked: 'boolean',
      playFlag: 'number',
      vipPlayFlag: 'number',
      vipFlag: 'number',
      songFee: 'number',
      coverImgUrl: 'string',
      qualities: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 信物链实体身份注册请求结构体
export class ThingsDidBaseRegisterRequest extends $tea.Model {
  // 信物链实体的所有者的分布式身份
  /**
   * @example
   * "did:mychain:6c9f6cde4f63103d25ab1d9893242547a8518d8f51bff1a9da44e4f8537a9816"
   */
  ownerTenantDid?: string;
  // 信物链实体的使用方的分布式身份列表
  /**
   * @example
   * ["did:mychain:xxxx1","did:mychain:xxxx2"]
   */
  userDid?: string[];
  // 信物链实体身份
  // DID_TYPE_DEVICE_ALIYUN: 阿里云设备
  // DID_TYPE_DEVICE_PEGASUS: 链机设备
  // DID_TYPE_DEVICE_MCU: MCU设备
  // DID_TYPE_DEVICE_INTEL: intel设备
  // DID_TYPE_DEVICE_DEVICE: 默认设备
  // ...
  // DID_TYPE_CORPORATE:  组织实体
  // DID_TYPE_WAREHOUSE：仓库实体
  // DID_TYPE_SPACE： 空间实体
  /**
   * @example
   * "DID_TYPE_DEVICE_ALIYUN"
   */
  thingType: string;
  // 原始id，租户内同一类型实体唯一
  /**
   * @example
   * "aaaa123"
   */
  thingOriginId: string;
  // 实体原始名称
  /**
   * @example
   * "摄像头a11"
   */
  thingOriginName: string;
  // 实体版本
  /**
   * @example
   * "1.0.0"
   */
  thingVersion: string;
  // 业务编码
  /**
   * @example
   * null
   */
  bizType?: string;
  // 信物链实体附加信息
  // 不同实体身份，有不同的json组织格式，参考另外技术文档
  /**
   * @example
   * "附加信息"
   */
  thingExtraParams?: string;
  static names(): { [key: string]: string } {
    return {
      ownerTenantDid: 'owner_tenant_did',
      userDid: 'user_did',
      thingType: 'thing_type',
      thingOriginId: 'thing_origin_id',
      thingOriginName: 'thing_origin_name',
      thingVersion: 'thing_version',
      bizType: 'biz_type',
      thingExtraParams: 'thing_extra_params',
    };
  }

  static types(): { [key: string]: any } {
    return {
      ownerTenantDid: 'string',
      userDid: { 'type': 'array', 'itemType': 'string' },
      thingType: 'string',
      thingOriginId: 'string',
      thingOriginName: 'string',
      thingVersion: 'string',
      bizType: 'string',
      thingExtraParams: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产线压测任务对象
export class OnlinePressureTestTask extends $tea.Model {
  // DATE
  gmtCreate?: string;
  // 修改时间	
  // 
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  gmtModified?: string;
  // 产线场景码	
  // 
  /**
   * @example
   * MAYI-0001 
   */
  scene: string;
  // 压测的目标设备可信信根设备的唯一标识，JSONArray字符串	
  // 
  /**
   * @example
   * [ {"componentId": "864964060327592"} {"componentId": "864964060327592"} ]
   */
  componentIdList: string;
  // 客户侧的压测报告	
  // 
  /**
   * @example
   * [ { "name":"流量消耗", "consumption":"100KB", "asExpected":true }, { "name":"功耗", "consumption":"25mA", "asExpected":true }, { "name":"OTA升级" "asExpected":true } ] } 
   */
  customerPtReport?: string;
  // 压测开始时间	
  // 
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  ptStartTime: string;
  // 压测结束时间	
  // 
  /**
   * @example
   * 2018-10-10T10:10:00Z
   */
  ptEndTime: string;
  // RUNNING: 正在执行 SUCCESS : 测试通过 FAILED : 测试不通过	
  // 
  /**
   * @example
   * RUNNING
   */
  ptStatus: string;
  // 关联SIT环境的工单ID	
  // 
  /**
   * @example
   * 1122
   */
  workOrderId?: string;
  // 关联SIT环境的项目ID	
  // 
  /**
   * @example
   * 11223344
   */
  projectId: string;
  // 产线压测任务ID
  /**
   * @example
   * 11223344566
   */
  ptTaskId: string;
  // 压测不通过的原因
  /**
   * @example
   * 数据验签失败
   */
  failureReason: string;
  // 拓展信息
  /**
   * @example
   * {...}
   */
  extraInfo?: string;
  static names(): { [key: string]: string } {
    return {
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
      scene: 'scene',
      componentIdList: 'component_id_list',
      customerPtReport: 'customer_pt_report',
      ptStartTime: 'pt_start_time',
      ptEndTime: 'pt_end_time',
      ptStatus: 'pt_status',
      workOrderId: 'work_order_id',
      projectId: 'project_id',
      ptTaskId: 'pt_task_id',
      failureReason: 'failure_reason',
      extraInfo: 'extra_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      gmtCreate: 'string',
      gmtModified: 'string',
      scene: 'string',
      componentIdList: 'string',
      customerPtReport: 'string',
      ptStartTime: 'string',
      ptEndTime: 'string',
      ptStatus: 'string',
      workOrderId: 'string',
      projectId: 'string',
      ptTaskId: 'string',
      failureReason: 'string',
      extraInfo: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 客户对应设备
export class CustomerDeviceItem extends $tea.Model {
  // id
  /**
   * @example
   * 1
   */
  id: number;
  // 租户id
  /**
   * @example
   * tenant_id
   */
  tenantId: string;
  // 账号id
  /**
   * @example
   * 账号id
   */
  accountId: string;
  //  设备品类-型号-规格  
  /**
   * @example
   *  设备品类-型号-规格  
   */
  deviceType: string;
  // 设备sn
  /**
   * @example
   * SN
   */
  deviceSn: string;
  // 设备did
  /**
   * @example
   * dasdf
   */
  deviceDid: string;
  // 服务有效期
  /**
   * @example
   * 服务有效期
   */
  valideTime: string;
  // 设备状态
  /**
   * @example
   * INIT
   */
  deviceStatus: string;
  // 服务状态
  /**
   * @example
   * INIT
   */
  serviceStatus: string;
  // 屏幕状态 开屏、锁屏
  /**
   * @example
   * 屏幕状态
   */
  screenStatus?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      tenantId: 'tenant_id',
      accountId: 'account_id',
      deviceType: 'device_type',
      deviceSn: 'device_sn',
      deviceDid: 'device_did',
      valideTime: 'valide_time',
      deviceStatus: 'device_status',
      serviceStatus: 'service_status',
      screenStatus: 'screen_status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'number',
      tenantId: 'string',
      accountId: 'string',
      deviceType: 'string',
      deviceSn: 'string',
      deviceDid: 'string',
      valideTime: 'string',
      deviceStatus: 'string',
      serviceStatus: 'string',
      screenStatus: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 部标数据查询接口中返回的聚合统计指标结构体
export class JtExtraData extends $tea.Model {
  // 查询的时间范围内的行驶总里程
  /**
   * @example
   * 312
   */
  deltaMileage: number;
  // 最大车速
  /**
   * @example
   * 60
   */
  maxSpeed: number;
  // 平均车速
  /**
   * @example
   * 60
   */
  avgSpeed: number;
  static names(): { [key: string]: string } {
    return {
      deltaMileage: 'delta_mileage',
      maxSpeed: 'max_speed',
      avgSpeed: 'avg_speed',
    };
  }

  static types(): { [key: string]: any } {
    return {
      deltaMileage: 'number',
      maxSpeed: 'number',
      avgSpeed: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 知识库文档信息（I-0133 K10）
export class OpenApiKbDocumentInfo extends $tea.Model {
  // 文档ID（K07 状态查询/K08 删除的入参）
  /**
   * @example
   * undefined
   */
  docId: string;
  // 文件名
  /**
   * @example
   * undefined
   */
  fileName: string;
  // 文件类型（TXT/MD/JSON/CSV/XLSX/XLS/DOCX/DOC/PDF）
  /**
   * @example
   * undefined
   */
  fileType?: string;
  // 文件大小（字节）
  /**
   * @example
   * undefined
   */
  fileSize?: string;
  // 解析状态：PENDING/PROCESSING/COMPLETED/FAILED
  /**
   * @example
   * undefined
   */
  status: string;
  // 解析失败原因（脱敏；仅 FAILED 时有值）
  /**
   * @example
   * undefined
   */
  errorMessage?: string;
  // 解析任务ID（可能尚未分配）
  /**
   * @example
   * undefined
   */
  parseTaskId?: string;
  // 创建时间（ISO 8601 带时区）
  /**
   * @example
   * undefined
   */
  createdAt: string;
  static names(): { [key: string]: string } {
    return {
      docId: 'doc_id',
      fileName: 'file_name',
      fileType: 'file_type',
      fileSize: 'file_size',
      status: 'status',
      errorMessage: 'error_message',
      parseTaskId: 'parse_task_id',
      createdAt: 'created_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      docId: 'string',
      fileName: 'string',
      fileType: 'string',
      fileSize: 'string',
      status: 'string',
      errorMessage: 'string',
      parseTaskId: 'string',
      createdAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 按计费口径分组的小计；仅存在不同计费口径时返回
export class TurnUsageBillingItem extends $tea.Model {
  // 计费项标识
  /**
   * @example
   * undefined
   */
  billingItemId: string;
  // 模型名
  /**
   * @example
   * undefined
   */
  model?: string;
  // 该组汇总
  /**
   * @example
   * undefined
   */
  totalUsage: TurnUsageTotal;
  static names(): { [key: string]: string } {
    return {
      billingItemId: 'billing_item_id',
      model: 'model',
      totalUsage: 'total_usage',
    };
  }

  static types(): { [key: string]: any } {
    return {
      billingItemId: 'string',
      model: 'string',
      totalUsage: TurnUsageTotal,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 用户通行证创建详情
export class XrUserTicketInfo extends $tea.Model {
  // xr通行证资源池名称
  /**
   * @example
   * 资源池001
   */
  xrTicketPoolName: string;
  // 购买数量
  /**
   * @example
   * 10
   */
  count: number;
  static names(): { [key: string]: string } {
    return {
      xrTicketPoolName: 'xr_ticket_pool_name',
      count: 'count',
    };
  }

  static types(): { [key: string]: any } {
    return {
      xrTicketPoolName: 'string',
      count: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// Skill项（I-0133）
export class OpenApiSkillInfo extends $tea.Model {
  /**
   * @example
   * undefined
   */
  name: string;
  /**
   * @example
   * undefined
   */
  description: string;
  static names(): { [key: string]: string } {
    return {
      name: 'name',
      description: 'description',
    };
  }

  static types(): { [key: string]: any } {
    return {
      name: 'string',
      description: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 组织请求注册更新结构体，应用在注册/更新API的ThingExtraParams
export class CorporateReqModel extends $tea.Model {
  // 组织地址
  /**
   * @example
   * xxxxx
   */
  address?: string;
  // 运营地址
  /**
   * @example
   * ""
   */
  businessAddress?: string;
  // 经营类目
  /**
   * @example
   * ""
   */
  businessScope?: string;
  // 注册时间，字符串类型
  /**
   * @example
   * "注册时间"
   */
  certifyDate?: string;
  // 营业执照有效期，字符串
  /**
   * @example
   * ""
   */
  licenceExpireDate?: string;
  // 国家
  /**
   * @example
   * CN
   */
  nation?: string;
  // 组织类型
  /**
   * @example
   * LimitedCompany
   */
  type?: string;
  static names(): { [key: string]: string } {
    return {
      address: 'address',
      businessAddress: 'business_address',
      businessScope: 'business_scope',
      certifyDate: 'certify_date',
      licenceExpireDate: 'licence_expire_date',
      nation: 'nation',
      type: 'type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      address: 'string',
      businessAddress: 'string',
      businessScope: 'string',
      certifyDate: 'string',
      licenceExpireDate: 'string',
      nation: 'string',
      type: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 产品信息（I-0133）
export class OpenApiProductItem extends $tea.Model {
  /**
   * @example
   * id_example
   */
  productKey: string;
  // 产品业务云实例，非网关product_instance_id；由服务端按认证租户和productKey映射
  /**
   * @example
   * business_instance_example
   */
  instanceId: string;
  /**
   * @example
   * 测试产品
   */
  name: string;
  /**
   * @example
   * 示例说明
   */
  description: string;
  /**
   * @example
   * id_example
   */
  categoryId: string;
  /**
   * @example
   * undefined
   */
  serviceForm: string;
  // 枚举:LICENSE,INSTANCE
  /**
   * @example
   * LICENSE
   */
  authorizationMode: string;
  /**
   * @example
   * undefined
   */
  activationType: string;
  /**
   * @example
   * undefined
   */
  networkMode?: string;
  /**
   * @example
   * undefined
   */
  externalId?: string;
  /**
   * @example
   * undefined
   */
  longMemoryEnabled: boolean;
  /**
   * @example
   * 2026-11-17T00:00:00+08:00
   */
  createdAt: string;
  /**
   * @example
   * undefined
   */
  defaultTemplate: OpenApiTemplateInfo;
  /**
   * @example
   * undefined
   */
  plugins: OpenApiPluginInfo[];
  static names(): { [key: string]: string } {
    return {
      productKey: 'product_key',
      instanceId: 'instance_id',
      name: 'name',
      description: 'description',
      categoryId: 'category_id',
      serviceForm: 'service_form',
      authorizationMode: 'authorization_mode',
      activationType: 'activation_type',
      networkMode: 'network_mode',
      externalId: 'external_id',
      longMemoryEnabled: 'long_memory_enabled',
      createdAt: 'created_at',
      defaultTemplate: 'default_template',
      plugins: 'plugins',
    };
  }

  static types(): { [key: string]: any } {
    return {
      productKey: 'string',
      instanceId: 'string',
      name: 'string',
      description: 'string',
      categoryId: 'string',
      serviceForm: 'string',
      authorizationMode: 'string',
      activationType: 'string',
      networkMode: 'string',
      externalId: 'string',
      longMemoryEnabled: 'boolean',
      createdAt: 'string',
      defaultTemplate: OpenApiTemplateInfo,
      plugins: { 'type': 'array', 'itemType': OpenApiPluginInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// OTA升级包模块响应
export class OTAModuleResponse extends $tea.Model {
  // 主键id
  /**
   * @example
   * 636804107650338816
   */
  id?: string;
  // 租户id
  /**
   * @example
   * POPVPRVV
   */
  tenantId?: string;
  // 可信物联唯一产品标识
  /**
   * @example
   * B7uwSpw2dAaxhZ8nJt
   */
  trustProductKey?: string;
  // 产品名称
  /**
   * @example
   * 产品名称
   */
  productName?: string;
  // 模块名称
  /**
   * @example
   * CAT1_OTA
   */
  moduleName?: string;
  // 模块别名
  /**
   * @example
   * 模块别名
   */
  aliasName?: string;
  // 模块描述
  /**
   * @example
   * 模块描述
   */
  description?: string;
  // KYT模块唯一标识
  /**
   * @example
   * 2bace9c5bdd54b2781a5d325055ada57
   */
  mid?: string;
  // 创建时间
  /**
   * @example
   * 1773998631000
   */
  gmtCreate?: string;
  // 更新时间
  /**
   * @example
   * 1773998631000
   */
  gmtModified?: string;
  static names(): { [key: string]: string } {
    return {
      id: 'id',
      tenantId: 'tenant_id',
      trustProductKey: 'trust_product_key',
      productName: 'product_name',
      moduleName: 'module_name',
      aliasName: 'alias_name',
      description: 'description',
      mid: 'mid',
      gmtCreate: 'gmt_create',
      gmtModified: 'gmt_modified',
    };
  }

  static types(): { [key: string]: any } {
    return {
      id: 'string',
      tenantId: 'string',
      trustProductKey: 'string',
      productName: 'string',
      moduleName: 'string',
      aliasName: 'string',
      description: 'string',
      mid: 'string',
      gmtCreate: 'string',
      gmtModified: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// iotbasic数控设备信息（不包含出库信息）
export class IotbasicDigitalKeyDeviceNoShipInfo extends $tea.Model {
  // 设备id
  /**
   * @example
   * 125839
   */
  devid: string;
  // 设备sn
  /**
   * @example
   * 9726001010008SC30N96
   */
  sn: string;
  // ccid
  /**
   * @example
   * 898602B1191870002179
   */
  ccid: string;
  // imei
  /**
   * @example
   * 866311069827503
   */
  imei: string;
  // tbox固件版本号(16进制)
  /**
   * @example
   * 80000109
   */
  ver: string;
  // PEPS系统固件版本号(16进制)
  /**
   * @example
   * 81070205
   */
  pepsVer: string;
  // 蓝牙固件版本号(16进制)
  /**
   * @example
   * 80090204
   */
  bleVer: string;
  static names(): { [key: string]: string } {
    return {
      devid: 'devid',
      sn: 'sn',
      ccid: 'ccid',
      imei: 'imei',
      ver: 'ver',
      pepsVer: 'peps_ver',
      bleVer: 'ble_ver',
    };
  }

  static types(): { [key: string]: any } {
    return {
      devid: 'string',
      sn: 'string',
      ccid: 'string',
      imei: 'string',
      ver: 'string',
      pepsVer: 'string',
      bleVer: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 事件数据
export class EventData extends $tea.Model {
  // 数据内容
  /**
   * @example
   * { "DEVICE-ID": "ABC123", "IMEI": "868331011992179", "HEART-BEAT-TIME": 1699053387008 }
   */
  content: string;
  // 可信设备ID
  /**
   * @example
   * 7213004826408435712
   */
  trustIotDeviceId?: number;
  // 业务ID
  /**
   * @example
   * 20240815
   */
  bizId?: string;
  // 设备数据签名
  /**
   * @example
   * 8e084d95c5ac9198b01b9f6b8040b2daa35a3e2706a472295f52ec0966119383d7654eb2c1f67eb563194ab9d2197fcd8fcb5232308927e708257ebea8ce1cda
   */
  signature?: string;
  // 设备数据间接上报时，服务端补充数据
  /**
   * @example
   * {"PRICE":2.2,"NUMBER":3}
   */
  extraData?: string;
  static names(): { [key: string]: string } {
    return {
      content: 'content',
      trustIotDeviceId: 'trust_iot_device_id',
      bizId: 'biz_id',
      signature: 'signature',
      extraData: 'extra_data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      content: 'string',
      trustIotDeviceId: 'number',
      bizId: 'string',
      signature: 'string',
      extraData: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 设备规格信息体
export class IotBasicDeviceSpecs extends $tea.Model {
  // 厂商编码
  /**
   * @example
   * telpo
   */
  corpValue: string;
  // 厂商名称
  /**
   * @example
   * 天波
   */
  corpName: string;
  // 型号名称
  /**
   * @example
   * TPS1231
   */
  modelName: string;
  // 型号编码
  /**
   * @example
   * TPS123
   */
  modelValue: string;
  // 防疫机
  /**
   * @example
   * 设备品类名称
   */
  categoryName: string;
  // 设备品类编码
  /**
   * @example
   * antmic
   */
  categoryCode: string;
  // 规格ID
  /**
   * @example
   * 12321321
   */
  specsId: number;
  // 规格名称
  /**
   * @example
   * 规格名称
   */
  specsName: string;
  // 规格编码
  /**
   * @example
   * 规格编码
   */
  specsValue: string;
  // 规格参数
  /**
   * @example
   * 规格参数
   */
  specsParam: string;
  static names(): { [key: string]: string } {
    return {
      corpValue: 'corp_value',
      corpName: 'corp_name',
      modelName: 'model_name',
      modelValue: 'model_value',
      categoryName: 'category_name',
      categoryCode: 'category_code',
      specsId: 'specs_id',
      specsName: 'specs_name',
      specsValue: 'specs_value',
      specsParam: 'specs_param',
    };
  }

  static types(): { [key: string]: any } {
    return {
      corpValue: 'string',
      corpName: 'string',
      modelName: 'string',
      modelValue: 'string',
      categoryName: 'string',
      categoryCode: 'string',
      specsId: 'number',
      specsName: 'string',
      specsValue: 'string',
      specsParam: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

// 订单批量同步单个请求体
export class DeviceorderRequest extends $tea.Model {
  // 订单id
  /**
   * @example
   * 20034932
   */
  orderId: string;
  // 支付状态
  /**
   * @example
   * PAID,UNPAID,PAYMENT_FAILED
   */
  orderStatus: string;
  // 商家唯一id
  /**
   * @example
   * 30099234
   */
  merchantId: string;
  // 设备订单元素集合
  orderDeviceList: IotBasicDeviceOrderItem[];
  // 订单总金额，精确到小数点后两位
  /**
   * @example
   * 22220.98
   */
  totalAmount: string;
  static names(): { [key: string]: string } {
    return {
      orderId: 'order_id',
      orderStatus: 'order_status',
      merchantId: 'merchant_id',
      orderDeviceList: 'order_device_list',
      totalAmount: 'total_amount',
    };
  }

  static types(): { [key: string]: any } {
    return {
      orderId: 'string',
      orderStatus: 'string',
      merchantId: 'string',
      orderDeviceList: { 'type': 'array', 'itemType': IotBasicDeviceOrderItem },
      totalAmount: 'string',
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

export class QueryBlockchainBotIotagentUseridsRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 客户租户名
  tenantId: string;
  pageIndex: number;
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      tenantId: 'tenant_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      tenantId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentUseridsResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total?: number;
  pageSize?: number;
  pageNum?: number;
  // user_id 列表
  pages?: string[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageSize: 'page_size',
      pageNum: 'page_num',
      pages: 'pages',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageSize: 'number',
      pageNum: 'number',
      pages: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class TestBlockchainBotIotagentPluginRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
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
  pluginId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      pluginId: 'plugin_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      pluginId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class TestBlockchainBotIotagentPluginResponse extends $tea.Model {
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

export class QueryBlockchainBotIoaAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId?: string;
  // 客户端ID，一般是设备MAC地址，若没有agentId时可传入client_id查询对应的agent_id
  clientId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIoaAgentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体信息视图对象
  agentInfo?: AgentInfoVO;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentInfo: 'agent_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentInfo: AgentInfoVO,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SaveBlockchainBotIoaAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 智能体名称
  agentName?: string;
  // 语言Code
  langCode?: string;
  // 音色ID
  ttsVoiceId?: string;
  // 系统提示词
  systemPrompt?: string;
  // 父模板智能体ID
  parentTemplateAgentId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      agentName: 'agent_name',
      langCode: 'lang_code',
      ttsVoiceId: 'tts_voice_id',
      systemPrompt: 'system_prompt',
      parentTemplateAgentId: 'parent_template_agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      agentName: 'string',
      langCode: 'string',
      ttsVoiceId: 'string',
      systemPrompt: 'string',
      parentTemplateAgentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SaveBlockchainBotIoaAgentResponse extends $tea.Model {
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

export class QueryBlockchainBotIoaTemplatesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 客户端ID（如MAC地址）
  clientId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIoaTemplatesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体模板 VO集合
  templateAgentList?: AgentInfoVO[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      templateAgentList: 'template_agent_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      templateAgentList: { 'type': 'array', 'itemType': AgentInfoVO },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentchatHistoryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 会话ID
  sessionId: string;
  // 页码
  pageIndex: number;
  // 分页大小
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      sessionId: 'session_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      sessionId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentchatHistoryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 分页结果总数
  total?: number;
  // 当前页码 （从第一页开始）
  pageNum?: number;
  // 每页大小
  pageSize?: number;
  // 总页数
  pages?: number;
  // 对话内容集合
  list?: AiAgentChatHistoryBO[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageNum: 'page_num',
      pageSize: 'page_size',
      pages: 'pages',
      list: 'list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageNum: 'number',
      pageSize: 'number',
      pages: 'number',
      list: { 'type': 'array', 'itemType': AiAgentChatHistoryBO },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentSessionsRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 客户端ID
  clientId: string;
  // 用户ID
  userId?: string;
  // 页码
  pageIndex: number;
  // 分页大小
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      clientId: 'client_id',
      userId: 'user_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      clientId: 'string',
      userId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentSessionsResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 分页结果总数
  total?: number;
  // 当前页码 （从第一页开始）
  pageNum?: number;
  // 每页大小
  pageSize?: number;
  // 总页数
  pages?: number;
  // 会话集合
  list?: AgentSessionVO[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageNum: 'page_num',
      pageSize: 'page_size',
      pages: 'pages',
      list: 'list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageNum: 'number',
      pageSize: 'number',
      pages: 'number',
      list: { 'type': 'array', 'itemType': AgentSessionVO },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentAideviceRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 保留字段，暂时不使用
  deviceId?: string;
  // 用户ID
  userId: string;
  // 客户租户ID
  tenantId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      deviceId: 'device_id',
      userId: 'user_id',
      tenantId: 'tenant_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      deviceId: 'string',
      userId: 'string',
      tenantId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentAideviceResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 用户ID
  userId?: string;
  status?: number;
  // 客户租户ID
  tenantId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      userId: 'user_id',
      status: 'status',
      tenantId: 'tenant_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      userId: 'string',
      status: 'number',
      tenantId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentThingmodelrangeRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 用户ID
  userId: string;
  // 设备ID，保留字段，暂不使用
  deviceId?: string;
  featureId: string;
  // 客户租户ID
  tenantId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      userId: 'user_id',
      deviceId: 'device_id',
      featureId: 'feature_id',
      tenantId: 'tenant_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      userId: 'string',
      deviceId: 'string',
      featureId: 'string',
      tenantId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentThingmodelrangeResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  hasData?: boolean;
  firstReportTime?: string;
  latestReportTime?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      hasData: 'has_data',
      firstReportTime: 'first_report_time',
      latestReportTime: 'latest_report_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      hasData: 'boolean',
      firstReportTime: 'string',
      latestReportTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentThingmodeldataRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  userId: string;
  featureId: string;
  deviceId?: string;
  startTime?: string;
  endTime?: string;
  pageIndex?: number;
  pageSize?: number;
  // 租户ID
  tenantId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      userId: 'user_id',
      featureId: 'feature_id',
      deviceId: 'device_id',
      startTime: 'start_time',
      endTime: 'end_time',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      tenantId: 'tenant_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      userId: 'string',
      featureId: 'string',
      deviceId: 'string',
      startTime: 'string',
      endTime: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      tenantId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentThingmodeldataResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total?: number;
  pageNum?: number;
  pageSize?: number;
  // 总页数
  pages?: number;
  list?: AiAgentThingModelData[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageNum: 'page_num',
      pageSize: 'page_size',
      pages: 'pages',
      list: 'list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageNum: 'number',
      pageSize: 'number',
      pages: 'number',
      list: { 'type': 'array', 'itemType': AiAgentThingModelData },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetsignurlBlockchainBotIotagentPlugincontractRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 插件ID，由蚂蚁侧提供
  pluginId: string;
  // 客户端ID，一般是设备 MAC 地址
  clientId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pluginId: 'plugin_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pluginId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GetsignurlBlockchainBotIotagentPlugincontractResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 签约 URL
  signUrl?: string;
  // 签约URL过期时间
  expireTime?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      signUrl: 'sign_url',
      expireTime: 'expire_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      signUrl: 'string',
      expireTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentPlugincontractRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 插件ID，由蚂蚁侧提供
  pluginId: string;
  // 客户端ID，一般是设备 MAC 地址
  clientId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pluginId: 'plugin_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pluginId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentPlugincontractResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 签约状态：SIGNED（已签约）/ UNSIGNED（未签约）/ SIGNING（签约中）
  contractStatus?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      contractStatus: 'contract_status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      contractStatus: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentUseridRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 租户名
  tenantId: string;
  // 页码
  pageIndex?: number;
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      tenantId: 'tenant_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      tenantId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentUseridResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 对应租户名下的user_id
  userIdList?: string[];
  total?: number;
  pageNum?: number;
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      userIdList: 'user_id_list',
      total: 'total',
      pageNum: 'page_num',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      userIdList: { 'type': 'array', 'itemType': 'string' },
      total: 'number',
      pageNum: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentFeatureRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 租户名
  tenantId: string;
  // 要素项目ID
  assetElementProjectId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      tenantId: 'tenant_id',
      assetElementProjectId: 'asset_element_project_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      tenantId: 'string',
      assetElementProjectId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentFeatureResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // ThingModelFeatureList
  data?: ThingModelFeatureResponse[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      data: 'data',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      data: { 'type': 'array', 'itemType': ThingModelFeatureResponse },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体名称
  agentName: string;
  // 实例Id
  instanceId: string;
  // 系统提示词
  systemPrompt?: string;
  // 模型提供方
  modelProvider: string;
  // 模型名称
  modelId: string;
  // sklil内容
  skills?: SkillInfo[];
  // mcp配置
  mcps?: McpInfo[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentName: 'agent_name',
      instanceId: 'instance_id',
      systemPrompt: 'system_prompt',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      skills: 'skills',
      mcps: 'mcps',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentName: 'string',
      instanceId: 'string',
      systemPrompt: 'string',
      modelProvider: 'string',
      modelId: 'string',
      skills: { 'type': 'array', 'itemType': SkillInfo },
      mcps: { 'type': 'array', 'itemType': McpInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentAgentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // agentId
  agentId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体id
  agentId: string;
  // 智能体名字
  agentName: string;
  // 智能体提示词
  systemPrompt?: string;
  // 模型提供方
  modelProvider: string;
  // 模型id
  modelId: string;
  // skill集合
  skills: SkillInfo[];
  // mcp配置
  mcps?: McpInfo[];
  // 实例id，不允许编辑
  instanceId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      agentName: 'agent_name',
      systemPrompt: 'system_prompt',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      skills: 'skills',
      mcps: 'mcps',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      agentName: 'string',
      systemPrompt: 'string',
      modelProvider: 'string',
      modelId: 'string',
      skills: { 'type': 'array', 'itemType': SkillInfo },
      mcps: { 'type': 'array', 'itemType': McpInfo },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentAgentResponse extends $tea.Model {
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

export class DeleteBlockchainBotIotagentAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体Id
  agentId: string;
  // 实例ID
  instanceId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotagentAgentResponse extends $tea.Model {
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

export class ListBlockchainBotIotagentAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 实例id
  instanceId: string;
  // 当前页
  pageIndex: number;
  // 页面大小
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      instanceId: 'instance_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      instanceId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentAgentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体列表
  agentInfoList?: AgentInfo[];
  // 总页数
  pages?: number;
  // 总数
  total?: number;
  // 当前页
  pageIndex?: number;
  // 页面大小
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentInfoList: 'agent_info_list',
      pages: 'pages',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentInfoList: { 'type': 'array', 'itemType': AgentInfo },
      pages: 'number',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentAgentteamRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 实例Id
  instanceId: string;
  // 智能体名称
  agentName: string;
  // 系统提示词
  systemPrompt?: string;
  // 模型提供方
  modelProvider: string;
  // 实例id
  modelId: string;
  // 子智能体ids
  subAgents: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      instanceId: 'instance_id',
      agentName: 'agent_name',
      systemPrompt: 'system_prompt',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      subAgents: 'sub_agents',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      instanceId: 'string',
      agentName: 'string',
      systemPrompt: 'string',
      modelProvider: 'string',
      modelId: 'string',
      subAgents: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentAgentteamResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体ID
  agentId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentAgentteamRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 实例id
  instanceId: string;
  // 系统提示词
  systemPrompt?: string;
  // 模型提供方
  modelProvider: string;
  // 模型
  modelId: string;
  // 子智能体ids
  subAgents: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      systemPrompt: 'system_prompt',
      modelProvider: 'model_provider',
      modelId: 'model_id',
      subAgents: 'sub_agents',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      systemPrompt: 'string',
      modelProvider: 'string',
      modelId: 'string',
      subAgents: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentAgentteamResponse extends $tea.Model {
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

export class DetailBlockchainBotIotagentAgentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体id
  agentId: string;
  // 实例ID
  instanceId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotagentAgentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体详情
  agentInfo?: AgentInfo;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentInfo: 'agent_info',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentInfo: AgentInfo,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；设备模式可省略，由 client_id 权威绑定解析唯一 Agent；存量模式保留必传；显式传入须与解析结果一致（I-0152）
  agentId?: string;
  // 用户ID；可省略；设备模式未传时由服务端分配会话级匿名身份并保存；后续从 Session 继承（I-0152）
  userId?: string;
  // 设备标识（如 MAC/IMEI）；设备模式主入口：按权威绑定解析 Agent/业务实例；存量模式为可选绑定校验（I-0152）
  clientId?: string;
  // 实例ID；设备绑定归属唯一时可省略，歧义时须补传；显式传入须与归属一致否则拒绝（I-0152）
  instanceId?: string;
  // 客户端类型，可选；支持 DEFAULT_IOA_API（默认）、MOBILE_IOA_API（移动端 H5/App）、WEB_IOA_API（PC 网页端），不传默认走 DEFAULT_IOA_API
  clientType?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      userId: 'user_id',
      clientId: 'client_id',
      instanceId: 'instance_id',
      clientType: 'client_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      userId: 'string',
      clientId: 'string',
      instanceId: 'string',
      clientType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话id
  sessionId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionId: 'session_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class RenameBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 实例id
  instanceId: string;
  // session名称
  sessionName: string;
  // session Id
  sessionId: string;
  // 用户Id
  userId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionName: 'session_name',
      sessionId: 'session_id',
      userId: 'user_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionName: 'string',
      sessionId: 'string',
      userId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class RenameBlockchainBotIotagentSessionResponse extends $tea.Model {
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

export class DeleteBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 会话Id
  sessionId: string;
  // 实例id
  instanceId: string;
  // agentid
  agentId: string;
  // 用户id
  userId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      sessionId: 'session_id',
      instanceId: 'instance_id',
      agentId: 'agent_id',
      userId: 'user_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      sessionId: 'string',
      instanceId: 'string',
      agentId: 'string',
      userId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotagentSessionResponse extends $tea.Model {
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

export class HistoryBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  agentId?: string;
  // 会话id
  sessionId: string;
  // 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  instanceId?: string;
  // 用户id
  userId?: string;
  // 页面大小
  pageSize: number;
  // 当前页面
  pageIndex: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      sessionId: 'session_id',
      instanceId: 'instance_id',
      userId: 'user_id',
      pageSize: 'page_size',
      pageIndex: 'page_index',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      sessionId: 'string',
      instanceId: 'string',
      userId: 'string',
      pageSize: 'number',
      pageIndex: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class HistoryBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话历史
  sessionList?: string;
  // 总条数
  total?: number;
  // 总页数
  pages?: number;
  // 当前页
  pageIndex?: number;
  // 页面大小
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionList: 'session_list',
      total: 'total',
      pages: 'pages',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionList: 'string',
      total: 'number',
      pages: 'number',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；设备模式可省略（改传 client_id）；存量模式保留（I-0152）
  agentId?: string;
  // 用户ID；仅作可选过滤，不作为授权依据（I-0152）
  userId?: string;
  // 设备标识（如 MAC/IMEI）；设备维度查会话列表（I-0152）：返回该设备绑定的会话，不因改绑把历史归到新 Agent
  clientId?: string;
  // 实例ID；设备模式可省略；存量模式保留（I-0152）
  instanceId?: string;
  // 会话更新时间筛选区间起点（毫秒时间戳，闭区间）；上游按日期加载时传当天 00:00:00.000；与 end_time 可只传其一，不传则该侧不限
  startTime?: number;
  // 会话更新时间筛选区间终点（毫秒时间戳，闭区间）；上游按日期加载时传当天 23:59:59.999；与 start_time 可只传其一，不传则该侧不限
  endTime?: number;
  // 当前页
  pageIndex: number;
  // 页面大小
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      userId: 'user_id',
      clientId: 'client_id',
      instanceId: 'instance_id',
      startTime: 'start_time',
      endTime: 'end_time',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      userId: 'string',
      clientId: 'string',
      instanceId: 'string',
      startTime: 'number',
      endTime: 'number',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // session 信息
  sessionList?: SessionInfo[];
  // 总数
  total?: number;
  // 总页数
  pages?: number;
  // 当前页面
  pageIndex?: number;
  // 页面大小
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionList: 'session_list',
      total: 'total',
      pages: 'pages',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionList: { 'type': 'array', 'itemType': SessionInfo },
      total: 'number',
      pages: 'number',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ChatBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；已有会话可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152 设备会话身份继承）
  agentId?: string;
  // 会话id
  sessionId: string;
  // 用户ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
  userId?: string;
  // 会话类型；文本新建可省略，默认 text；不放宽非文本协议（I-0152）
  type?: string;
  // 问题（新建模式必填；携 resume 续接时互斥不传）
  query?: string;
  // 附件
  attachFiles?: FileInfo[];
  // josn字符串
  extraParams?: string;
  // 续接结构体 JSON（系分 §8.1.1）：{turnId 必填, afterSequence 可选, command 可选={type:DECIDE/ANSWER/CANCEL, expectedVersion, payload}}；payload 键 camelCase：DECIDE={interactionId,decision,scope} ANSWER={interactionId,answer} CANCEL={reason}
  resume?: string;
  // 用户侧模型选择（§8.1.2）：本地模型目录稳定键（如 dtmaas/deepseek-flash），独立顶层参数唯一入口；仅新建 Turn 可传，省略沿默认配置，空/非法值拒绝；不得经 extra_params 携带
  modelKey?: string;
  // 用户侧思考等级选择（§8.1.2）：受控选项，须为选中模型目录声明 supported_efforts 内取值（model.list 返回），非法值拒绝；仅新建 Turn 可传，不得经 extra_params 携带
  reasoningEffort?: string;
  // 客户端工具定义（I-0152 第十一键）：OpenAI 风格 function 工具定义的 JSON 数组字符串；仅新建 Turn 可传，携 resume 时不得携带；省略或 [] 保持原授权工具链；非空与原授权插件工具增量合并，不能关闭或替换原工具；与原工具重名拒绝；extra_params 内出现 tools 作为执行配置将被拒绝
  tools?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      sessionId: 'session_id',
      userId: 'user_id',
      type: 'type',
      query: 'query',
      attachFiles: 'attach_files',
      extraParams: 'extra_params',
      resume: 'resume',
      modelKey: 'model_key',
      reasoningEffort: 'reasoning_effort',
      tools: 'tools',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      sessionId: 'string',
      userId: 'string',
      type: 'string',
      query: 'string',
      attachFiles: { 'type': 'array', 'itemType': FileInfo },
      extraParams: 'string',
      resume: 'string',
      modelKey: 'string',
      reasoningEffort: 'string',
      tools: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ChatBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 返回的json信息（SSE 帧流：CHAT_INIT/回放/命令收据/业务事件/stream_end）
  chatCompletionObject?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      chatCompletionObject: 'chat_completion_object',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      chatCompletionObject: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class InterruptBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  agentId?: string;
  // 会话id
  sessionId: string;
  // 用户ID
  userId?: string;
  // 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      sessionId: 'session_id',
      userId: 'user_id',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      sessionId: 'string',
      userId: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class InterruptBlockchainBotIotagentSessionResponse extends $tea.Model {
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

export class PushBlockchainBotIotagentMessageRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 消息ID，用于幂等
  messageId: string;
  // 指令类型。消息播报用 AUDIO_BROADCAST；未来可扩展其他指令
  operationType: string;
  // 播报/指令文案
  instruction: string;
  // 已解析的设备身份（tenantId/agentId/clientType/clientId/sessionId），非aiotdatalink调用时，需传；
  // aiotdatalink调用时，不传。
  source?: string;
  // 用户身份ID，source 没传时用，当aiotdatalink调用时必传
  outUserId?: string;
  // 用户身份类型，source没传时用，当aiotdatalink调用时必传
  // 取值范围：ALIPAY_UID->支付宝UID;
  outUserType?: string;
  // 业务扩展信息宽字段，值是有效的json。aiotdatalink调用时的AntFinanceAssistant业务消息字段（screenText/screenTip/messageType/generatedTime/contextId/contextExpireTime/priority 等）放这里
  extraInfo?: string;
  // 最晚允许播放时间。超时消息不播报
  expireTime: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      messageId: 'message_id',
      operationType: 'operation_type',
      instruction: 'instruction',
      source: 'source',
      outUserId: 'out_user_id',
      outUserType: 'out_user_type',
      extraInfo: 'extra_info',
      expireTime: 'expire_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      messageId: 'string',
      operationType: 'string',
      instruction: 'string',
      source: 'string',
      outUserId: 'string',
      outUserType: 'string',
      extraInfo: 'string',
      expireTime: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PushBlockchainBotIotagentMessageResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 受理标识，后续可通过该标识查询消息/指令推送进度
  receiptId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      receiptId: 'receipt_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      receiptId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QuerypushstatusBlockchainBotIotagentMessageRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // push接口返回的受理标识，与message_id至少填一个
  receiptId?: string;
  // 消息ID，与receipt_id至少填一个
  messageId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      receiptId: 'receipt_id',
      messageId: 'message_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      receiptId: 'string',
      messageId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QuerypushstatusBlockchainBotIotagentMessageResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 推送消息的受理标识
  receiptId?: string;
  // 消息ID
  messageId?: string;
  // 客户端ID
  clientId?: string;
  // 最后的状态更新时间
  updateTime?: string;
  // 失败的异常信息
  failedReason?: string;
  // 状态，取值范围：PENDING->已入队；WAITING->等待中（设备离线/忙碌）;EXECUTING->已下发设备、执行中；SUCCEEDED->成功；FAILED->失败；EXPIRED->已过期
  status?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      receiptId: 'receipt_id',
      messageId: 'message_id',
      clientId: 'client_id',
      updateTime: 'update_time',
      failedReason: 'failed_reason',
      status: 'status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      receiptId: 'string',
      messageId: 'string',
      clientId: 'string',
      updateTime: 'string',
      failedReason: 'string',
      status: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListfilesBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体id
  agentId: string;
  // 实例id
  instanceId: string;
  // 用户id
  userId?: string;
  // 会话id
  sessionId: string;
  // 当前页
  pageIndex: number;
  // 页面大小
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      userId: 'user_id',
      sessionId: 'session_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      userId: 'string',
      sessionId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListfilesBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 空间id
  workspaceId?: string;
  // 文件列表
  data?: FileInfo[];
  // 总记录
  total?: number;
  // 10
  pages?: number;
  // 当前页面
  pageIndex?: number;
  // 页面大小
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      workspaceId: 'workspace_id',
      data: 'data',
      total: 'total',
      pages: 'pages',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      workspaceId: 'string',
      data: { 'type': 'array', 'itemType': FileInfo },
      total: 'number',
      pages: 'number',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FliedownloadBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 空间id
  workspaceId: string;
  // 文件id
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
  // 实例ID
  instanceId: string;
  // 会话id
  sessionId: string;
  // 用户id
  userId?: string;
  // 智能体id
  agentId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      workspaceId: 'workspace_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      userId: 'user_id',
      agentId: 'agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      workspaceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      userId: 'string',
      agentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FliedownloadBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 文件信息
  file?: FileInfo;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      file: 'file',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      file: FileInfo,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FilepreviewBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  workspaceId: string;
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
  instanceId: string;
  sessionId: string;
  userId?: string;
  agentId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      workspaceId: 'workspace_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      userId: 'user_id',
      agentId: 'agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      workspaceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      userId: 'string',
      agentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FilepreviewBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  file?: PreviewFileInfo;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      file: 'file',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      file: PreviewFileInfo,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PushBlockchainBotIotagentAudioscribeRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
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
  type: string;
  messageId: string;
  targetPluginId: string;
  // 如： audio_push、status_query、detail_query、asr_retry、summary_retry
  messageType: string;
  // 业务字段，JSON格式
  payload: string;
  // Unix Epoch 毫秒
  timestamp: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      type: 'type',
      messageId: 'message_id',
      targetPluginId: 'target_plugin_id',
      messageType: 'message_type',
      payload: 'payload',
      timestamp: 'timestamp',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      type: 'string',
      messageId: 'string',
      targetPluginId: 'string',
      messageType: 'string',
      payload: 'string',
      timestamp: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PushBlockchainBotIotagentAudioscribeResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  type?: string;
  messageId?: string;
  targetPluginId?: string;
  messageType?: string;
  // 业务响应，json格式
  payload?: string;
  // Unix Epoch 毫秒
  timestamp?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      type: 'type',
      messageId: 'message_id',
      targetPluginId: 'target_plugin_id',
      messageType: 'message_type',
      payload: 'payload',
      timestamp: 'timestamp',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      type: 'string',
      messageId: 'string',
      targetPluginId: 'string',
      messageType: 'string',
      payload: 'string',
      timestamp: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ExecBlockchainBotIotagentPluginRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // dt-plugin
  type: string;
  messageId: string;
  // audio_scribe
  targetPluginId: string;
  messageType: string;
  // 业务数据，JSON格式
  payload: string;
  // Unix Epoch 毫秒
  timestamp: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      type: 'type',
      messageId: 'message_id',
      targetPluginId: 'target_plugin_id',
      messageType: 'message_type',
      payload: 'payload',
      timestamp: 'timestamp',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      type: 'string',
      messageId: 'string',
      targetPluginId: 'string',
      messageType: 'string',
      payload: 'string',
      timestamp: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ExecBlockchainBotIotagentPluginResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  type?: string;
  targetPluginId?: string;
  messageId?: string;
  messageType?: string;
  // 业务响应数据，JSON格式
  payload?: string;
  // Unix Epoch 毫秒
  timestamp?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      type: 'type',
      targetPluginId: 'target_plugin_id',
      messageId: 'message_id',
      messageType: 'message_type',
      payload: 'payload',
      timestamp: 'timestamp',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      type: 'string',
      targetPluginId: 'string',
      messageId: 'string',
      messageType: 'string',
      payload: 'string',
      timestamp: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PushBlockchainBotIotagentWorkspaceRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  fileName: string;
  mediaType: string;
  sizeBytes: number;
  sha256?: string;
  clientId?: string;
  sessionId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileName: 'file_name',
      mediaType: 'media_type',
      sizeBytes: 'size_bytes',
      sha256: 'sha256',
      clientId: 'client_id',
      sessionId: 'session_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileName: 'string',
      mediaType: 'string',
      sizeBytes: 'number',
      sha256: 'string',
      clientId: 'string',
      sessionId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PushBlockchainBotIotagentWorkspaceResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  fileId?: string;
  // 短期OSS PUT 预签名URL
  uploadUrl?: string;
  expireAt?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      fileId: 'file_id',
      uploadUrl: 'upload_url',
      expireAt: 'expire_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      fileId: 'string',
      uploadUrl: 'string',
      expireAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmBlockchainBotIotagentWorkspaceRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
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
  sizeBytes?: number;
  sha256?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      sizeBytes: 'size_bytes',
      sha256: 'sha256',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      sizeBytes: 'number',
      sha256: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmBlockchainBotIotagentWorkspaceResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  fileId?: string;
  fileName?: string;
  mediaType?: string;
  sizeBytes?: number;
  createdAt?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      fileId: 'file_id',
      fileName: 'file_name',
      mediaType: 'media_type',
      sizeBytes: 'size_bytes',
      createdAt: 'created_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      fileId: 'string',
      fileName: 'string',
      mediaType: 'string',
      sizeBytes: 'number',
      createdAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // token 类型，取值范围：NONE=未登录 / ANONYMOUS=匿名 token / FORMAL=正式登录
  tokenType?: string;
  // 昵称
  nickname?: string;
  // 头像 URL
  avatarUrl?: string;
  // 性别，取值范围：0=未知 / 1=男 / 2=女
  gender?: number;
  // VIP 类型，取值范围：FREE=非会员 / BLACK_VIP=黑胶 VIP / SVIP=SVIP / SINGLE_DEVICE=单设备会员
  vipType?: string;
  // VIP 到期时间（毫秒时间戳）
  vipExpireTime?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      tokenType: 'token_type',
      nickname: 'nickname',
      avatarUrl: 'avatar_url',
      gender: 'gender',
      vipType: 'vip_type',
      vipExpireTime: 'vip_expire_time',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      tokenType: 'string',
      nickname: 'string',
      avatarUrl: 'string',
      gender: 'number',
      vipType: 'string',
      vipExpireTime: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LoginurlBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LoginurlBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 云音乐 H5 登录 URL
  loginUrl?: string;
  // OAuth state（回调校验用）
  state?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      loginUrl: 'login_url',
      state: 'state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      loginUrl: 'string',
      state: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PlayhistoryBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  // 返回条数，默认 50
  limit?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
      limit: 'limit',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
      limit: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class PlayhistoryBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 历史歌曲列表
  songs?: AgentMusicSong[];
  // 总数
  total?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      songs: 'songs',
      total: 'total',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      songs: { 'type': 'array', 'itemType': AgentMusicSong },
      total: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FavoritesBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  // 返回条数，默认 30
  limit?: number;
  // 偏移量，默认 0
  offset?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
      limit: 'limit',
      offset: 'offset',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
      limit: 'number',
      offset: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FavoritesBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 红心歌曲列表
  songs?: AgentMusicSong[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      songs: 'songs',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      songs: { 'type': 'array', 'itemType': AgentMusicSong },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LyricsBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  // 歌曲 ID
  songId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
      songId: 'song_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
      songId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LyricsBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 原文歌词（带时间戳）
  lyric?: string;
  // 译文歌词
  transLyric?: string;
  // 纯文本歌词
  txtLyric?: string;
  // 是否无歌词（true=无歌词）
  noLyric?: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      lyric: 'lyric',
      transLyric: 'trans_lyric',
      txtLyric: 'txt_lyric',
      noLyric: 'no_lyric',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      lyric: 'string',
      transLyric: 'string',
      txtLyric: 'string',
      noLyric: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LikeBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  // 歌曲 ID
  songId: string;
  // 红心操作：true=喜欢，false=取消
  isLike: boolean;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
      songId: 'song_id',
      isLike: 'is_like',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
      songId: 'string',
      isLike: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LikeBlockchainBotIotagentMusicResponse extends $tea.Model {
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

export class LogoutBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID，与client_id至少填1项
  agentId?: string;
  // 客户端 ID，与agent_id至少填1项
  clientId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      clientId: 'client_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      clientId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class LogoutBlockchainBotIotagentMusicResponse extends $tea.Model {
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

export class CallbackBlockchainBotIotagentMusicRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 云音乐授权码
  code: string;
  // 云音乐CSRF状态码
  state: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      code: 'code',
      state: 'state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      code: 'string',
      state: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CallbackBlockchainBotIotagentMusicResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体ID
  agentId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UsageBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  agentId?: string;
  // 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
  instanceId?: string;
  // 会话ID
  sessionId: string;
  // 页码，从1开始，默认1
  pageIndex: number;
  // 每页数量，默认20
  pageSize: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UsageBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话总量（全量聚合，不随分页变化）
  sessionUsage?: SessionUsage;
  // 总轮次数
  total?: number;
  // 本页轮次明细
  turns?: TurnModelCallsUsages[];
  // 上下文占用分析（基于最后一次模型调用估算）
  context?: ContextOccupancy;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionUsage: 'session_usage',
      total: 'total',
      turns: 'turns',
      context: 'context',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionUsage: SessionUsage,
      total: 'number',
      turns: { 'type': 'array', 'itemType': TurnModelCallsUsages },
      context: ContextOccupancy,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ActionBlockchainBotIotagentSessioncontextRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体 ID
  agentId: string;
  // 实例 ID
  instanceId: string;
  // 会话ID
  sessionId: string;
  // 操作类型：COMPACT_CURRENT
  operationType: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      operationType: 'operation_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      operationType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ActionBlockchainBotIotagentSessioncontextResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 操作 ID
  operationId?: string;
  // 操作状态：RUNNING / SUCCEEDED / FAILED
  status?: string;
  // 原会话 ID
  sessionId?: string;
  // 失败原因（FAILED 时返回）
  failureReason?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      operationId: 'operation_id',
      status: 'status',
      sessionId: 'session_id',
      failureReason: 'failure_reason',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      operationId: 'string',
      status: 'string',
      sessionId: 'string',
      failureReason: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentSessioncontextactionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 实例ID
  instanceId: string;
  // 会话ID
  sessionId: string;
  // 操作 ID（从 action 接口获取）
  operationId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      operationId: 'operation_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      operationId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotIotagentSessioncontextactionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 操作 ID
  operationId?: string;
  // 操作状态：RUNNING / SUCCEEDED / FAILED
  status?: string;
  // 会话ID
  sessionId?: string;
  // 失败原因（FAILED 时返回）
  failureReason?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      operationId: 'operation_id',
      status: 'status',
      sessionId: 'session_id',
      failureReason: 'failure_reason',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      operationId: 'string',
      status: 'string',
      sessionId: 'string',
      failureReason: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentDailysummaryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 设备客户端ID；与 agent_id 至少传一个
  clientId?: string;
  // 智能体ID；与 client_id 至少传一个，两者同时传入时必须与设备绑定的智能体一致
  agentId?: string;
  // 总结日期，格式 yyyy-MM-dd，按 GMT+8 自然日
  date: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      clientId: 'client_id',
      agentId: 'agent_id',
      date: 'date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      clientId: 'string',
      agentId: 'string',
      date: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QueryBlockchainBotAgentDailysummaryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 智能体ID
  agentId?: string;
  // 总结日期，格式 yyyy-MM-dd
  date?: string;
  // 总结正文；为空表示尚未生成或当日无对话
  content?: string;
  // 总结最近更新时间；content 为空时不返回
  gmtModified?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
      date: 'date',
      content: 'content',
      gmtModified: 'gmt_modified',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
      date: 'string',
      content: 'string',
      gmtModified: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GenerateBlockchainBotAgentDailysummaryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 设备客户端ID
  clientId: string;
  // 智能体ID；传入时必须与设备绑定的智能体一致
  agentId?: string;
  // 总结日期，格式 yyyy-MM-dd，按 GMT+8 自然日
  date: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      clientId: 'client_id',
      agentId: 'agent_id',
      date: 'date',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      clientId: 'string',
      agentId: 'string',
      date: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class GenerateBlockchainBotAgentDailysummaryResponse extends $tea.Model {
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

export class TrajectoryBlockchainBotIotagentSessionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 实例ID
  instanceId: string;
  // 会话ID
  sessionId: string;
  // 作用域类型 TURNS|CONTEXT_OPERATIONS，默认 TURNS
  scope?: string;
  // 分页游标，首次为空
  cursor?: string;
  // 每页大小 1-50，默认 20
  pageSize?: number;
  // 诊断标签过滤，逗号分隔
  diagnostics?: string;
  // 关键词搜索，最长100字
  keyword?: string;
  // 排序 NONE|DURATION|TOKENS
  topBy?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      scope: 'scope',
      cursor: 'cursor',
      pageSize: 'page_size',
      diagnostics: 'diagnostics',
      keyword: 'keyword',
      topBy: 'top_by',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      scope: 'string',
      cursor: 'string',
      pageSize: 'number',
      diagnostics: 'string',
      keyword: 'string',
      topBy: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class TrajectoryBlockchainBotIotagentSessionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 轮次索引列表(JSON)
  scopesJson?: string;
  // 覆盖状态(JSON)
  coverageJson?: string;
  // 下一页游标
  nextCursor?: string;
  // 总轮次数
  totalScopes?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      scopesJson: 'scopes_json',
      coverageJson: 'coverage_json',
      nextCursor: 'next_cursor',
      totalScopes: 'total_scopes',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      scopesJson: 'string',
      coverageJson: 'string',
      nextCursor: 'string',
      totalScopes: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StepsBlockchainBotIotagentSessionTrajectoryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID
  agentId: string;
  // 实例ID
  instanceId: string;
  // 会话ID
  sessionId: string;
  // 轮次ID或操作ID
  turnId: string;
  // 分页游标，首次为空
  cursor?: string;
  // 每页大小 1-200，默认 100
  pageSize?: number;
  // 定位步骤ID，首次定位用，不可与cursor同传
  focusStepId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      instanceId: 'instance_id',
      sessionId: 'session_id',
      turnId: 'turn_id',
      cursor: 'cursor',
      pageSize: 'page_size',
      focusStepId: 'focus_step_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      instanceId: 'string',
      sessionId: 'string',
      turnId: 'string',
      cursor: 'string',
      pageSize: 'number',
      focusStepId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StepsBlockchainBotIotagentSessionTrajectoryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 执行步骤列表(JSON)
  stepsJson?: string;
  // 下一页游标
  nextCursor?: string;
  // 总步骤数
  totalSteps?: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      stepsJson: 'steps_json',
      nextCursor: 'next_cursor',
      totalSteps: 'total_steps',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      stepsJson: 'string',
      nextCursor: 'string',
      totalSteps: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadurlBlockchainBotIotagentFilesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 文件名
  fileName: string;
  // 媒体类型
  mediaType: string;
  // 文件字节数
  sizeBytes: string;
  // 内容 SHA-256（十六进制小写）
  sha256: string;
  // 客户端绑定 ID（租户绑定鉴权锚点）
  clientId: string;
  // 会话ID（scene=SESSION_FILE 时必填）
  sessionId?: string;
  // 上传场景：SESSION_FILE（默认，会话附件）/SKILL_PACKAGE（SKILL 上传暂存）
  scene?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileName: 'file_name',
      mediaType: 'media_type',
      sizeBytes: 'size_bytes',
      sha256: 'sha256',
      clientId: 'client_id',
      sessionId: 'session_id',
      scene: 'scene',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileName: 'string',
      mediaType: 'string',
      sizeBytes: 'string',
      sha256: 'string',
      clientId: 'string',
      sessionId: 'string',
      scene: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadurlBlockchainBotIotagentFilesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 文件ID
  fileId?: string;
  // OSS 预签名 PUT 地址
  uploadUrl?: string;
  // 上传窗口过期时间
  expireAt?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      fileId: 'file_id',
      uploadUrl: 'upload_url',
      expireAt: 'expire_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      fileId: 'string',
      uploadUrl: 'string',
      expireAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmBlockchainBotIotagentFilesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 文件ID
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
  // 声明字节数（校验一致）
  sizeBytes?: string;
  // 声明 SHA-256（校验一致）
  sha256?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
      sizeBytes: 'size_bytes',
      sha256: 'sha256',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
      sizeBytes: 'string',
      sha256: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ConfirmBlockchainBotIotagentFilesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 文件ID
  fileId?: string;
  // 文件名
  fileName?: string;
  // 媒体类型
  mediaType?: string;
  // 字节数
  sizeBytes?: string;
  // 确认时间
  createdAt?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      fileId: 'file_id',
      fileName: 'file_name',
      mediaType: 'media_type',
      sizeBytes: 'size_bytes',
      createdAt: 'created_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      fileId: 'string',
      fileName: 'string',
      mediaType: 'string',
      sizeBytes: 'string',
      createdAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FileurlBlockchainBotIotagentFilesRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 文件ID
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
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileObject: 'fileObject',
      fileObjectName: 'fileObjectName',
      fileId: 'file_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileObject: 'Readable',
      fileObjectName: 'string',
      fileId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class FileurlBlockchainBotIotagentFilesResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 文件ID
  fileId?: string;
  // 短期预签名下载地址
  fileUrl?: string;
  // 下载地址过期时间（ISO-8601）
  expireAt?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      fileId: 'file_id',
      fileUrl: 'file_url',
      expireAt: 'expire_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      fileId: 'string',
      fileUrl: 'string',
      expireAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class MountBlockchainBotIotagentKbRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 目标 Agent ID
  agentId: string;
  // 知识库 ID
  kbId: string;
  // 产品实例 ID（共享租户/实例范围接入时传入校验可见性）
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      kbId: 'kb_id',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      kbId: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class MountBlockchainBotIotagentKbResponse extends $tea.Model {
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

export class UnmountBlockchainBotIotagentKbRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 目标 Agent ID
  agentId: string;
  // 知识库 ID
  kbId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      kbId: 'kb_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      kbId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UnmountBlockchainBotIotagentKbResponse extends $tea.Model {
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

export class ListBlockchainBotIotagentKbRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 目标 Agent ID
  agentId: string;
  // 页码，从 1 开始，默认 1
  pageIndex?: number;
  // 每页数量，默认 20，最大 100
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentKbResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // Agent ID
  agentId?: string;
  // 挂载的知识库总数
  total: number;
  // 当前页码
  pageIndex: number;
  // 每页数量
  pageSize: number;
  // 当前页挂载的知识库列表
  items: OpenApiKbMountItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiKbMountItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentModelRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 可选能力位过滤（如 TEXT）；缺省返回全部启用模型，非法值 PARAM_INVALID 拒绝
  capability?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      capability: 'capability',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      capability: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentModelResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 返回的模型总数
  total: number;
  // 模型目录条目列表
  items: OpenApiModelItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      items: { 'type': 'array', 'itemType': OpenApiModelItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentTaskRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 任务 ID（对话轨迹或 task.list 获取）
  taskId: string;
  // 新标题；省略不修改
  title?: string;
  // 新内容（提醒事项文本）；省略不修改
  content?: string;
  // 新 cron 表达式（仅 CRON 周期任务可改，6 位 quartz 格式）；省略不修改
  cronExpr?: string;
  // 新一次性触发时间（仅 AT 一次性任务可改，ISO-8601）；省略不修改
  fireAt?: string;
  // 启停：true 恢复调度 / false 暂停；省略不改启停状态
  enabled?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      taskId: 'task_id',
      title: 'title',
      content: 'content',
      cronExpr: 'cron_expr',
      fireAt: 'fire_at',
      enabled: 'enabled',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      taskId: 'string',
      title: 'string',
      content: 'string',
      cronExpr: 'string',
      fireAt: 'string',
      enabled: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotagentTaskResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 任务 ID
  taskId: string;
  // 更新后任务状态：ACTIVE/PAUSED/CANCELLED
  status: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      taskId: 'task_id',
      status: 'status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      taskId: 'string',
      status: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotagentTaskRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 任务 ID（对话轨迹或 task.list 获取）
  taskId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      taskId: 'task_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      taskId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotagentTaskResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 任务 ID
  taskId: string;
  // 删除后状态：CANCELLED
  status: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      taskId: 'task_id',
      status: 'status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      taskId: 'string',
      status: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentTaskRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 按 Agent 过滤；省略查实例下全部任务
  agentId?: string;
  // 页码，从 1 开始，默认 1
  pageIndex?: number;
  // 每页条数，默认 10，上限 100
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotagentTaskResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 过滤的 Agent ID（省略过滤时为空）
  agentId?: string;
  // 任务总数
  total: number;
  // 当前页码
  pageIndex: number;
  // 每页条数
  pageSize: number;
  // 当前页任务列表
  items: OpenApiTaskItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agentId: 'agent_id',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agentId: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiTaskItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UsageBlockchainBotIotagentSessionTurnRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
  agentId?: string;
  // 会话ID
  sessionId: string;
  // 轮次ID（Chat 收流帧顶层 turnId）
  turnId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      agentId: 'agent_id',
      sessionId: 'session_id',
      turnId: 'turn_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      agentId: 'string',
      sessionId: 'string',
      turnId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UsageBlockchainBotIotagentSessionTurnResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话ID
  sessionId?: string;
  // 轮次ID
  turnId?: string;
  // 结算状态：PENDING（运行中/等待输入/待核实，退避补查）或 FINAL
  settlementStatus?: string;
  // 结算凭证号，仅 FINAL 有值；与 Chat 收流帧一致，按此幂等落账
  usageId?: string;
  // 结算计量是否完整（不表示业务成功），仅 FINAL 有值
  complete?: boolean;
  // Turn 开始至业务终态的墙钟耗时（毫秒），仅 FINAL 有值
  turnDurationMs?: number;
  // 整轮汇总，仅 FINAL 有值
  totalUsage?: TurnUsageTotal;
  // 逐次模型调用明细，仅 FINAL 有值
  modelCalls?: TurnUsageModelCall[];
  // 按计费口径分组小计，仅存在不同计费口径时返回
  usageByBillingItem?: TurnUsageBillingItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionId: 'session_id',
      turnId: 'turn_id',
      settlementStatus: 'settlement_status',
      usageId: 'usage_id',
      complete: 'complete',
      turnDurationMs: 'turn_duration_ms',
      totalUsage: 'total_usage',
      modelCalls: 'model_calls',
      usageByBillingItem: 'usage_by_billing_item',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionId: 'string',
      turnId: 'string',
      settlementStatus: 'string',
      usageId: 'string',
      complete: 'boolean',
      turnDurationMs: 'number',
      totalUsage: TurnUsageTotal,
      modelCalls: { 'type': 'array', 'itemType': TurnUsageModelCall },
      usageByBillingItem: { 'type': 'array', 'itemType': TurnUsageBillingItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 支付宝用户UID
  userId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      userId: 'user_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      userId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 是否已签约
  agreementSigned?: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      agreementSigned: 'agreement_signed',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      agreementSigned: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 支付宝用户UID
  userId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      userId: 'user_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      userId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 是否签约成功
  signSuccess?: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      signSuccess: 'sign_success',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      signSuccess: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 支付宝用户UID
  userId: string;
  // 语言
  language: string;
  // 用户/会话维度的扩展信息，JSON对应类型：map<string,string>
  userInfoMap: string;
  // 透传扩展参数，JSON对应类型：map<string,string>
  extParams: string;
  // 科技板块怎么样
  userQuery: string;
  // query 类型，枚举（手输：user_input、语音输入：voice_input、sug点击：card_click）
  queryType: string;
  // 会话 ID，用于上下文延续
  sessionId?: string;
  // 引用的上一轮 chatId（上下文引用，可空）
  refChatId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      userId: 'user_id',
      language: 'language',
      userInfoMap: 'user_info_map',
      extParams: 'ext_params',
      userQuery: 'user_query',
      queryType: 'query_type',
      sessionId: 'session_id',
      refChatId: 'ref_chat_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      userId: 'string',
      language: 'string',
      userInfoMap: 'string',
      extParams: 'string',
      userQuery: 'string',
      queryType: 'string',
      sessionId: 'string',
      refChatId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话ID,多轮场景需要回传
  sessionId?: string;
  // 扩展参数（JSON 字符串）
  extParams?: string;
  // 本轮对话唯一ID
  chatId?: string;
  // 响应文本
  response?: string;
  // 回复置信度分数
  score?: string;
  // 响应标题
  responseTitle?: string;
  // 回复生效的条件
  responseCondition?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      sessionId: 'session_id',
      extParams: 'ext_params',
      chatId: 'chat_id',
      response: 'response',
      score: 'score',
      responseTitle: 'response_title',
      responseCondition: 'response_condition',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      sessionId: 'string',
      extParams: 'string',
      chatId: 'string',
      response: 'string',
      score: 'string',
      responseTitle: 'string',
      responseCondition: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 请求内容，内容为json字符串
  chatRequest: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      chatRequest: 'chat_request',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      chatRequest: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 会话结果
  chatCompletionObject?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      chatCompletionObject: 'chat_completion_object',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      chatCompletionObject: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  name: string;
  description: string;
  categoryId: string;
  // 来自listCategories有效组合
  serviceForm: string;
  // 枚举:LICENSE,INSTANCE
  authorizationMode: string;
  // 来自listCategories的activationTypes
  activationType: string;
  // 来自品类目录
  networkMode?: string;
  externalId?: string;
  longMemoryEnabled?: boolean;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      name: 'name',
      description: 'description',
      categoryId: 'category_id',
      serviceForm: 'service_form',
      authorizationMode: 'authorization_mode',
      activationType: 'activation_type',
      networkMode: 'network_mode',
      externalId: 'external_id',
      longMemoryEnabled: 'long_memory_enabled',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      name: 'string',
      description: 'string',
      categoryId: 'string',
      serviceForm: 'string',
      authorizationMode: 'string',
      activationType: 'string',
      networkMode: 'string',
      externalId: 'string',
      longMemoryEnabled: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  productKey: string;
  // 产品业务云实例，非网关product_instance_id；设备导入无需传入
  instanceId: string;
  // 产品绑定的Agent接入凭证，非网关SK或IoTBasic原生Secret；仅首次，禁止日志记录
  productSecret: string;
  defaultTemplateId: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      productKey: 'product_key',
      instanceId: 'instance_id',
      productSecret: 'product_secret',
      defaultTemplateId: 'default_template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      productKey: 'string',
      instanceId: 'string',
      productSecret: 'string',
      defaultTemplateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  productKey: string;
  // 产品业务云实例，非网关product_instance_id；由服务端按认证租户和productKey映射
  instanceId: string;
  name: string;
  description: string;
  categoryId: string;
  serviceForm: string;
  // 枚举:LICENSE,INSTANCE
  authorizationMode: string;
  activationType: string;
  networkMode?: string;
  externalId?: string;
  longMemoryEnabled: boolean;
  createdAt: string;
  defaultTemplate: OpenApiTemplateInfo;
  plugins: OpenApiPluginInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      productKey: 'product_key',
      instanceId: 'instance_id',
      name: 'name',
      description: 'description',
      categoryId: 'category_id',
      serviceForm: 'service_form',
      authorizationMode: 'authorization_mode',
      activationType: 'activation_type',
      networkMode: 'network_mode',
      externalId: 'external_id',
      longMemoryEnabled: 'long_memory_enabled',
      createdAt: 'created_at',
      defaultTemplate: 'default_template',
      plugins: 'plugins',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      productKey: 'string',
      instanceId: 'string',
      name: 'string',
      description: 'string',
      categoryId: 'string',
      serviceForm: 'string',
      authorizationMode: 'string',
      activationType: 'string',
      networkMode: 'string',
      externalId: 'string',
      longMemoryEnabled: 'boolean',
      createdAt: 'string',
      defaultTemplate: OpenApiTemplateInfo,
      plugins: { 'type': 'array', 'itemType': OpenApiPluginInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  name?: string;
  description?: string;
  externalId?: string;
  longMemoryEnabled?: boolean;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      name: 'name',
      description: 'description',
      externalId: 'external_id',
      longMemoryEnabled: 'long_memory_enabled',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      name: 'string',
      description: 'string',
      externalId: 'string',
      longMemoryEnabled: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  productKey: string;
  updated: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      productKey: 'product_key',
      updated: 'updated',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      productKey: 'string',
      updated: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pageIndex?: number;
  pageSize?: number;
  name?: string;
  externalId?: string;
  // 枚举:LICENSE,INSTANCE
  authorizationMode?: string;
  from?: string;
  to?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      name: 'name',
      externalId: 'external_id',
      authorizationMode: 'authorization_mode',
      from: 'from',
      to: 'to',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      name: 'string',
      externalId: 'string',
      authorizationMode: 'string',
      from: 'string',
      to: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  items: OpenApiProductItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiProductItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductCategoryRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductCategoryResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  categories: OpenApiCategoryInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      categories: 'categories',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      categories: { 'type': 'array', 'itemType': OpenApiCategoryInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductTemplateGlobalRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pageIndex?: number;
  pageSize?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductTemplateGlobalResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  items: OpenApiTemplateInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiTemplateInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  // 支持的BCP47语言值，目录为准
  language?: string;
  voiceId?: string;
  rolePrompt?: string;
  modelId?: string;
  voiceParameters?: OpenApiVoiceParameters;
  name: string;
  baseTemplateId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      language: 'language',
      voiceId: 'voice_id',
      rolePrompt: 'role_prompt',
      modelId: 'model_id',
      voiceParameters: 'voice_parameters',
      name: 'name',
      baseTemplateId: 'base_template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      language: 'string',
      voiceId: 'string',
      rolePrompt: 'string',
      modelId: 'string',
      voiceParameters: OpenApiVoiceParameters,
      name: 'string',
      baseTemplateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  language: string;
  voiceId: string;
  rolePrompt: string;
  modelId: string;
  voiceParameters: OpenApiVoiceParameters;
  templateId: string;
  name: string;
  defaultTemplate: boolean;
  baseTemplateId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      language: 'language',
      voiceId: 'voice_id',
      rolePrompt: 'role_prompt',
      modelId: 'model_id',
      voiceParameters: 'voice_parameters',
      templateId: 'template_id',
      name: 'name',
      defaultTemplate: 'default_template',
      baseTemplateId: 'base_template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      language: 'string',
      voiceId: 'string',
      rolePrompt: 'string',
      modelId: 'string',
      voiceParameters: OpenApiVoiceParameters,
      templateId: 'string',
      name: 'string',
      defaultTemplate: 'boolean',
      baseTemplateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiTemplateInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiTemplateInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  templateId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  language: string;
  voiceId: string;
  rolePrompt: string;
  modelId: string;
  voiceParameters: OpenApiVoiceParameters;
  templateId: string;
  name: string;
  defaultTemplate: boolean;
  baseTemplateId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      language: 'language',
      voiceId: 'voice_id',
      rolePrompt: 'role_prompt',
      modelId: 'model_id',
      voiceParameters: 'voice_parameters',
      templateId: 'template_id',
      name: 'name',
      defaultTemplate: 'default_template',
      baseTemplateId: 'base_template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      language: 'string',
      voiceId: 'string',
      rolePrompt: 'string',
      modelId: 'string',
      voiceParameters: OpenApiVoiceParameters,
      templateId: 'string',
      name: 'string',
      defaultTemplate: 'boolean',
      baseTemplateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  templateId: string;
  // 支持的BCP47语言值，目录为准
  language?: string;
  voiceId?: string;
  rolePrompt?: string;
  modelId?: string;
  voiceParameters?: OpenApiVoiceParameters;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      templateId: 'template_id',
      language: 'language',
      voiceId: 'voice_id',
      rolePrompt: 'role_prompt',
      modelId: 'model_id',
      voiceParameters: 'voice_parameters',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      templateId: 'string',
      language: 'string',
      voiceId: 'string',
      rolePrompt: 'string',
      modelId: 'string',
      voiceParameters: OpenApiVoiceParameters,
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  templateId: string;
  updated: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      templateId: 'template_id',
      updated: 'updated',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      templateId: 'string',
      updated: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  templateId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  deleted: boolean;
  templateId: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      deleted: 'deleted',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      deleted: 'boolean',
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DefaultBlockchainBotIotsuccessProductTemplateRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  templateId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DefaultBlockchainBotIotsuccessProductTemplateResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 枚举:NEW_TEMPLATE_SELECTIONS
  effectiveFor: string;
  templateId: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      effectiveFor: 'effective_for',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      effectiveFor: 'string',
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductVoiceRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  language: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      language: 'language',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      language: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductVoiceResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiVoiceInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiVoiceInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductModelRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  region: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      region: 'region',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      region: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductModelResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiModelInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiModelInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductPluginStoreRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pageIndex?: number;
  pageSize?: number;
  // 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
  type?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      type: 'type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      type: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductPluginStoreResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  items: OpenApiPluginInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiPluginInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductPluginBindingRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductPluginBindingResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiBoundPluginInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiBoundPluginInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class BindBlockchainBotIotsuccessProductPluginRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  pluginIds: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      pluginIds: 'plugin_ids',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      pluginIds: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class BindBlockchainBotIotsuccessProductPluginResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  boundIds: string[];
  // 枚举:NEXT_INTERACTION
  effectiveFor: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      boundIds: 'bound_ids',
      effectiveFor: 'effective_for',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      boundIds: { 'type': 'array', 'itemType': 'string' },
      effectiveFor: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UnbindBlockchainBotIotsuccessProductPluginRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  pluginId: string;
  // 类型正确后由业务守卫判断；缺失或false返回CONFIRM_REQUIRED，只有true执行解绑
  confirm?: boolean;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      pluginId: 'plugin_id',
      confirm: 'confirm',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      pluginId: 'string',
      confirm: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UnbindBlockchainBotIotsuccessProductPluginResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 枚举:NEXT_INTERACTION
  effectiveFor: string;
  pluginId: string;
  productKey: string;
  unbound: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      effectiveFor: 'effective_for',
      pluginId: 'plugin_id',
      productKey: 'product_key',
      unbound: 'unbound',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      effectiveFor: 'string',
      pluginId: 'string',
      productKey: 'string',
      unbound: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadBlockchainBotIotsuccessProductSkillRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  fileName: string;
  // 解码不超过10MiB（评审初值），不得包含目录穿越
  contentBase64: string;
  name: string;
  description?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      fileName: 'file_name',
      contentBase64: 'content_base64',
      name: 'name',
      description: 'description',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      fileName: 'string',
      contentBase64: 'string',
      name: 'string',
      description: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadBlockchainBotIotsuccessProductSkillResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // createSkillPlugin返回插件ID
  pluginId: string;
  // 已解析文件名
  fileName: string;
  // 已保存包版本摘要
  revision: string;
  skillCount: number;
  skills: OpenApiSkillInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      pluginId: 'plugin_id',
      fileName: 'file_name',
      revision: 'revision',
      skillCount: 'skill_count',
      skills: 'skills',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      pluginId: 'string',
      fileName: 'string',
      revision: 'string',
      skillCount: 'number',
      skills: { 'type': 'array', 'itemType': OpenApiSkillInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductSkillRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 上传返回的插件ID
  pluginId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pluginId: 'plugin_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pluginId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductSkillResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  pluginId: string;
  // 既有Skill配置revision，缺失为null
  revision: string;
  // 已有资产启用状态；不等于安全审核通过
  enable: boolean;
  // 已有权威资产安全状态；未接通或源字段不存在为null，不虚构READY
  publishStatus: string;
  // 源记录有失败原因时脱敏返回，否则null
  errorMessage: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      pluginId: 'plugin_id',
      revision: 'revision',
      enable: 'enable',
      publishStatus: 'publish_status',
      errorMessage: 'error_message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      pluginId: 'string',
      revision: 'string',
      enable: 'boolean',
      publishStatus: 'string',
      errorMessage: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductMcpRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  url: string;
  // JSON对象字符串
  headers?: string;
  name: string;
  purpose: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      url: 'url',
      headers: 'headers',
      name: 'name',
      purpose: 'purpose',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      url: 'string',
      headers: 'string',
      name: 'string',
      purpose: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductMcpResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  pluginId: string;
  // 枚举:REVIEWING,READY,FAILED
  state: string;
  headerNames: string[];
  hasSecret: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      pluginId: 'plugin_id',
      state: 'state',
      headerNames: 'header_names',
      hasSecret: 'has_secret',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      pluginId: 'string',
      state: 'string',
      headerNames: { 'type': 'array', 'itemType': 'string' },
      hasSecret: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductMcpRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pluginId: string;
  url?: string;
  // JSON对象字符串
  headers?: string;
  purpose?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pluginId: 'plugin_id',
      url: 'url',
      headers: 'headers',
      purpose: 'purpose',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pluginId: 'string',
      url: 'string',
      headers: 'string',
      purpose: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductMcpResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  pluginId: string;
  updated: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      pluginId: 'plugin_id',
      updated: 'updated',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      pluginId: 'string',
      updated: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductMcpRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pluginId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pluginId: 'plugin_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pluginId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductMcpResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  deleted: boolean;
  pluginId: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      deleted: 'deleted',
      pluginId: 'plugin_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      deleted: 'boolean',
      pluginId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ValidateBlockchainBotIotsuccessProductMcpRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  url: string;
  // JSON对象字符串
  headers?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      url: 'url',
      headers: 'headers',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      url: 'string',
      headers: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ValidateBlockchainBotIotsuccessProductMcpResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  reachable: boolean;
  // 应用层鉴权结果；无可判定认证机制时为null，WebSocket握手不等于鉴权成功
  authenticated: boolean;
  // 完成initialize及initialized通知和tools/list；仅握手成功不得为true
  protocolReady: boolean;
  latencyMs: number;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      reachable: 'reachable',
      authenticated: 'authenticated',
      protocolReady: 'protocol_ready',
      latencyMs: 'latency_ms',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      reachable: 'boolean',
      authenticated: 'boolean',
      protocolReady: 'boolean',
      latencyMs: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ImportBlockchainBotIotsuccessProductDeviceRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 当前租户业务产品标识
  productKey: string;
  // 设备MAC列表；沿已有校验、去重与数量限制
  uidList: string[];
  // 可选产品模板标识，适配为已有templateAgentId
  templateId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      uidList: 'uid_list',
      templateId: 'template_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      uidList: { 'type': 'array', 'itemType': 'string' },
      templateId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ImportBlockchainBotIotsuccessProductDeviceResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 已有导入链已提交的MAC，不等于注册完成或已激活
  successUidList: string[];
  // 已有设备记录的MAC，可能仍在REGISTERING；沿旧名单语义
  existedUidList: string[];
  // 已有MAC校验判定无效的输入
  invalidUidList: string[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      successUidList: 'success_uid_list',
      existedUidList: 'existed_uid_list',
      invalidUidList: 'invalid_uid_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      successUidList: { 'type': 'array', 'itemType': 'string' },
      existedUidList: { 'type': 'array', 'itemType': 'string' },
      invalidUidList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductDeviceImportRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 认证租户内产品标识
  productKey: string;
  // 要查询的设备MAC列表，不查询新建task
  uidList: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      uidList: 'uid_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      uidList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductDeviceImportResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiDeviceImportStatusItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiDeviceImportStatusItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductKnowledgebaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  name: string;
  description?: string;
  // 实例ID，非必填，可用于产品实例间知识库隔离。
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      name: 'name',
      description: 'description',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      name: 'string',
      description: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class CreateBlockchainBotIotsuccessProductKnowledgebaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  // 映射kbName
  name: string;
  // 映射kbDescription
  description?: string;
  // 枚举:OFFICIAL,CUSTOM
  provider: string;
  enable: boolean;
  // 映射docCount
  contentCount: number;
  paragraphCount: number;
  // 沿现有关联查询聚合；不新增版本账本
  associatedProductKeys: string[];
  // 归属实例ID（按实例创建的知识库）；租户范围库为 null
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      name: 'name',
      description: 'description',
      provider: 'provider',
      enable: 'enable',
      contentCount: 'content_count',
      paragraphCount: 'paragraph_count',
      associatedProductKeys: 'associated_product_keys',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      name: 'string',
      description: 'string',
      provider: 'string',
      enable: 'boolean',
      contentCount: 'number',
      paragraphCount: 'number',
      associatedProductKeys: { 'type': 'array', 'itemType': 'string' },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductKnowledgebaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  pageIndex?: number;
  pageSize?: number;
  name?: string;
  // 实例ID：按实例严格过滤（instance_id = 该值，不包含租户范围库）；不传=租户全量
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      name: 'name',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      name: 'string',
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductKnowledgebaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  items: OpenApiKbInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiKbInfo },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductKnowledgebaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DetailBlockchainBotIotsuccessProductKnowledgebaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  // 映射kbName
  name: string;
  // 映射kbDescription
  description?: string;
  // 枚举:OFFICIAL,CUSTOM
  provider: string;
  enable: boolean;
  // 映射docCount
  contentCount: number;
  paragraphCount: number;
  // 沿现有关联查询聚合；不新增版本账本
  associatedProductKeys: string[];
  // 归属实例ID（按实例创建的知识库）；租户范围库为 null
  instanceId?: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      name: 'name',
      description: 'description',
      provider: 'provider',
      enable: 'enable',
      contentCount: 'content_count',
      paragraphCount: 'paragraph_count',
      associatedProductKeys: 'associated_product_keys',
      instanceId: 'instance_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      name: 'string',
      description: 'string',
      provider: 'string',
      enable: 'boolean',
      contentCount: 'number',
      paragraphCount: 'number',
      associatedProductKeys: { 'type': 'array', 'itemType': 'string' },
      instanceId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  name?: string;
  description?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      name: 'name',
      description: 'description',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      name: 'string',
      description: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  updated: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      updated: 'updated',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      updated: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  deleted: boolean;
  kbId: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      deleted: 'deleted',
      kbId: 'kb_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      deleted: 'boolean',
      kbId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  fileName: string;
  // 解码不超过10MiB（评审初值），不得包含目录穿越
  contentBase64: string;
  // 枚举:TXT,MD,JSON,CSV,XLSX,XLS,DOCX,DOC,PDF
  fileType: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      fileName: 'file_name',
      contentBase64: 'content_base64',
      fileType: 'file_type',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      fileName: 'string',
      contentBase64: 'string',
      fileType: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  // 已有ai_knowledge_document.doc_id
  docId: string;
  // 已有解析任务关联，接纳时可能尚未分配
  parseTaskId: string;
  // 枚举:PENDING,PROCESSING,COMPLETED,FAILED
  status: string;
  // 现有文档error_message，脱敏返回
  errorMessage: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      docId: 'doc_id',
      parseTaskId: 'parse_task_id',
      status: 'status',
      errorMessage: 'error_message',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      docId: 'string',
      parseTaskId: 'string',
      status: 'string',
      errorMessage: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  // 上传返回的已有文档ID
  docId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      docId: 'doc_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      docId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  // 已有ai_knowledge_document.doc_id
  docId: string;
  // 已有解析任务关联，接纳时可能尚未分配
  parseTaskId: string;
  // 枚举:PENDING,PROCESSING,COMPLETED,FAILED
  status: string;
  // 现有文档error_message，脱敏返回
  errorMessage: string;
  // 文件名
  fileName: string;
  // 文件类型
  fileType?: string;
  // 文件大小（字节）
  fileSize?: string;
  // 解析开始时间（ISO 8601 带时区；未开始为 null）
  parseStartTime?: string;
  // 创建时间（ISO 8601 带时区）
  createdAt: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      docId: 'doc_id',
      parseTaskId: 'parse_task_id',
      status: 'status',
      errorMessage: 'error_message',
      fileName: 'file_name',
      fileType: 'file_type',
      fileSize: 'file_size',
      parseStartTime: 'parse_start_time',
      createdAt: 'created_at',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      docId: 'string',
      parseTaskId: 'string',
      status: 'string',
      errorMessage: 'string',
      fileName: 'string',
      fileType: 'string',
      fileSize: 'string',
      parseStartTime: 'string',
      createdAt: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  docId: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      docId: 'doc_id',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      docId: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  docId: string;
  deleted: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      docId: 'doc_id',
      deleted: 'deleted',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      docId: 'string',
      deleted: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  // 枚举:ANY,ALL
  combine: string;
  keywords?: string[];
  intents?: string[];
  entities?: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      combine: 'combine',
      keywords: 'keywords',
      intents: 'intents',
      entities: 'entities',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      combine: 'string',
      keywords: { 'type': 'array', 'itemType': 'string' },
      intents: { 'type': 'array', 'itemType': 'string' },
      entities: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  kbId: string;
  updated: boolean;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      kbId: 'kb_id',
      updated: 'updated',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      kbId: 'string',
      updated: 'boolean',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  kbId: string;
  query: string;
  topK?: number;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      query: 'query',
      topK: 'top_k',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      query: 'string',
      topK: 'number',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiRecallItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiRecallItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductLicenseRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  pageIndex?: number;
  pageSize?: number;
  // 枚举:INACTIVE,ACTIVE,EXPIRED
  activationState?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      activationState: 'activation_state',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      activationState: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductLicenseResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  items: OpenApiLicenseItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiLicenseItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class OverviewBlockchainBotIotsuccessProductQuotaRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class OverviewBlockchainBotIotsuccessProductQuotaResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 枚举:LICENSE,INSTANCE
  authorizationMode: string;
  // 枚举:LICENSES,INSTANCE_POOL
  scope: string;
  // 多产品关联同一实例池时为true，池消费不等于单产品独占消费
  sharedPool: boolean;
  // 枚举:AGENT_REQUEST
  resourceType: string;
  total: number;
  used: number;
  // total-used，保留负值
  remaining: number;
  // 额度点，不是token或音频秒数；枚举:QUOTA_POINT
  unit: string;
  asOf: string;
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      authorizationMode: 'authorization_mode',
      scope: 'scope',
      sharedPool: 'shared_pool',
      resourceType: 'resource_type',
      total: 'total',
      used: 'used',
      remaining: 'remaining',
      unit: 'unit',
      asOf: 'as_of',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      authorizationMode: 'string',
      scope: 'string',
      sharedPool: 'boolean',
      resourceType: 'string',
      total: 'number',
      used: 'number',
      remaining: 'number',
      unit: 'string',
      asOf: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductQuotaConsumptionRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  productKey: string;
  pageIndex?: number;
  pageSize?: number;
  from: string;
  to: string;
  // 枚举:DAY,WEEK,MONTH
  granularity: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      from: 'from',
      to: 'to',
      granularity: 'granularity',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      from: 'string',
      to: 'string',
      granularity: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductQuotaConsumptionResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  total: number;
  pageIndex: number;
  pageSize: number;
  // 枚举:LICENSES,INSTANCE_POOL
  scope: string;
  sharedPool: boolean;
  // 枚举:AGENT_REQUEST
  resourceType: string;
  // 枚举:QUOTA_POINT
  unit: string;
  // 所有入口切换并完成在途处理和基准余额保存后的可靠覆盖起点；未知为null
  coverageFrom: string;
  // 当前请求范围中所有周期均有已提交流水覆盖
  complete: boolean;
  // 本次强一致查询时点，不是完整结算水位或跨页快照
  asOf: string;
  items: OpenApiQuotaConsumptionItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      scope: 'scope',
      sharedPool: 'shared_pool',
      resourceType: 'resource_type',
      unit: 'unit',
      coverageFrom: 'coverage_from',
      complete: 'complete',
      asOf: 'as_of',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      scope: 'string',
      sharedPool: 'boolean',
      resourceType: 'string',
      unit: 'string',
      coverageFrom: 'string',
      complete: 'boolean',
      asOf: 'string',
      items: { 'type': 'array', 'itemType': OpenApiQuotaConsumptionItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIoaProductDeviceImportRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 认证租户内产品标识
  productKey: string;
  // 要查询的设备MAC列表，不查询新建task
  uidList: string[];
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      productKey: 'product_key',
      uidList: 'uid_list',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      productKey: 'string',
      uidList: { 'type': 'array', 'itemType': 'string' },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class StatusBlockchainBotIoaProductDeviceImportResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  items: OpenApiDeviceImportStatusItem[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      items: { 'type': 'array', 'itemType': OpenApiDeviceImportStatusItem },
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest extends $tea.Model {
  // OAuth模式下的授权token
  authToken?: string;
  productInstanceId?: string;
  // 知识库ID
  kbId: string;
  // 当前页码（从 1 起）
  pageIndex?: number;
  // 每页条数（最大 100）
  pageSize?: number;
  // 按解析状态过滤：PENDING/PROCESSING/COMPLETED/FAILED（可选）
  status?: string;
  static names(): { [key: string]: string } {
    return {
      authToken: 'auth_token',
      productInstanceId: 'product_instance_id',
      kbId: 'kb_id',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      status: 'status',
    };
  }

  static types(): { [key: string]: any } {
    return {
      authToken: 'string',
      productInstanceId: 'string',
      kbId: 'string',
      pageIndex: 'number',
      pageSize: 'number',
      status: 'string',
    };
  }

  constructor(map?: { [key: string]: any }) {
    super(map);
  }
}

export class ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends $tea.Model {
  // 请求唯一ID，用于链路跟踪和问题排查
  reqMsgId?: string;
  // 结果码，一般OK表示调用成功
  resultCode?: string;
  // 异常信息的文本描述
  resultMsg?: string;
  // 过滤后总条数
  total: number;
  // 当前页码（从 1 起）
  pageIndex: number;
  // 每页条数（最大 100）
  pageSize: number;
  items: OpenApiKbDocumentInfo[];
  static names(): { [key: string]: string } {
    return {
      reqMsgId: 'req_msg_id',
      resultCode: 'result_code',
      resultMsg: 'result_msg',
      total: 'total',
      pageIndex: 'page_index',
      pageSize: 'page_size',
      items: 'items',
    };
  }

  static types(): { [key: string]: any } {
    return {
      reqMsgId: 'string',
      resultCode: 'string',
      resultMsg: 'string',
      total: 'number',
      pageIndex: 'number',
      pageSize: 'number',
      items: { 'type': 'array', 'itemType': OpenApiKbDocumentInfo },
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
          sdk_version: "1.5.8",
          _prod_code: "IOTAGENT",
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
   * Description: 查询租户下的userid
   * Summary: 查询租户下的userid
   */
  async queryBlockchainBotIotagentUserids(request: QueryBlockchainBotIotagentUseridsRequest): Promise<QueryBlockchainBotIotagentUseridsResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentUseridsEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询租户下的userid
   * Summary: 查询租户下的userid
   */
  async queryBlockchainBotIotagentUseridsEx(request: QueryBlockchainBotIotagentUseridsRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentUseridsResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentUseridsResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.userids.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentUseridsResponse({}));
  }

  /**
   * @remarks
   * Description: 测试用
   * Summary: 测试用
   */
  async testBlockchainBotIotagentPlugin(request: TestBlockchainBotIotagentPluginRequest): Promise<TestBlockchainBotIotagentPluginResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.testBlockchainBotIotagentPluginEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 测试用
   * Summary: 测试用
   */
  async testBlockchainBotIotagentPluginEx(request: TestBlockchainBotIotagentPluginRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<TestBlockchainBotIotagentPluginResponse> {
    if (!Util.isUnset(request.fileObject)) {
      let uploadReq = new CreateAntcloudGatewayxFileUploadRequest({
        authToken: request.authToken,
        apiCode: "blockchain.bot.iotagent.plugin.test",
        fileName: request.fileObjectName,
      });
      let uploadResp = await this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
      if (!AntchainUtil.isSuccess(uploadResp.resultCode, "ok")) {
        let testBlockchainBotIotagentPluginResponse = new TestBlockchainBotIotagentPluginResponse({
          reqMsgId: uploadResp.reqMsgId,
          resultCode: uploadResp.resultCode,
          resultMsg: uploadResp.resultMsg,
        });
        return testBlockchainBotIotagentPluginResponse;
      }

      let uploadHeaders = AntchainUtil.parseUploadHeaders(uploadResp.uploadHeaders);
      await AntchainUtil.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
      request.fileId = uploadResp.fileId;
      request.fileObject = null;
    }

    Util.validateModel(request);
    return $tea.cast<TestBlockchainBotIotagentPluginResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.plugin.test", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new TestBlockchainBotIotagentPluginResponse({}));
  }

  /**
   * @remarks
   * Description: 获取智能体信息
   * Summary: 获取智能体信息
   */
  async queryBlockchainBotIoaAgent(request: QueryBlockchainBotIoaAgentRequest): Promise<QueryBlockchainBotIoaAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIoaAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 获取智能体信息
   * Summary: 获取智能体信息
   */
  async queryBlockchainBotIoaAgentEx(request: QueryBlockchainBotIoaAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIoaAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIoaAgentResponse>(await this.doRequest("1.0", "blockchain.bot.ioa.agent.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIoaAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 更新智能体信息
   * Summary: 更新智能体信息
   */
  async saveBlockchainBotIoaAgent(request: SaveBlockchainBotIoaAgentRequest): Promise<SaveBlockchainBotIoaAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.saveBlockchainBotIoaAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 更新智能体信息
   * Summary: 更新智能体信息
   */
  async saveBlockchainBotIoaAgentEx(request: SaveBlockchainBotIoaAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SaveBlockchainBotIoaAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<SaveBlockchainBotIoaAgentResponse>(await this.doRequest("1.0", "blockchain.bot.ioa.agent.save", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SaveBlockchainBotIoaAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 查询用户可选的模板列表详情
   * Summary: 查询用户可选的模板列表详情
   */
  async queryBlockchainBotIoaTemplates(request: QueryBlockchainBotIoaTemplatesRequest): Promise<QueryBlockchainBotIoaTemplatesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIoaTemplatesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询用户可选的模板列表详情
   * Summary: 查询用户可选的模板列表详情
   */
  async queryBlockchainBotIoaTemplatesEx(request: QueryBlockchainBotIoaTemplatesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIoaTemplatesResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIoaTemplatesResponse>(await this.doRequest("1.0", "blockchain.bot.ioa.templates.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIoaTemplatesResponse({}));
  }

  /**
   * @remarks
   * Description: 查询聊天记录
   * Summary: 查询聊天记录
   */
  async queryBlockchainBotAgentchatHistory(request: QueryBlockchainBotAgentchatHistoryRequest): Promise<QueryBlockchainBotAgentchatHistoryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotAgentchatHistoryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询聊天记录
   * Summary: 查询聊天记录
   */
  async queryBlockchainBotAgentchatHistoryEx(request: QueryBlockchainBotAgentchatHistoryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotAgentchatHistoryResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotAgentchatHistoryResponse>(await this.doRequest("1.0", "blockchain.bot.agentchat.history.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotAgentchatHistoryResponse({}));
  }

  /**
   * @remarks
   * Description: 查询 Session 列表
   * Summary: 查询 Session 列表
   */
  async queryBlockchainBotAgentSessions(request: QueryBlockchainBotAgentSessionsRequest): Promise<QueryBlockchainBotAgentSessionsResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotAgentSessionsEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询 Session 列表
   * Summary: 查询 Session 列表
   */
  async queryBlockchainBotAgentSessionsEx(request: QueryBlockchainBotAgentSessionsRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotAgentSessionsResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotAgentSessionsResponse>(await this.doRequest("1.0", "blockchain.bot.agent.sessions.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotAgentSessionsResponse({}));
  }

  /**
   * @remarks
   * Description: 查询ai设备可用状态
   * Summary: 查询ai设备可用状态
   */
  async queryBlockchainBotIotagentAidevice(request: QueryBlockchainBotIotagentAideviceRequest): Promise<QueryBlockchainBotIotagentAideviceResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentAideviceEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询ai设备可用状态
   * Summary: 查询ai设备可用状态
   */
  async queryBlockchainBotIotagentAideviceEx(request: QueryBlockchainBotIotagentAideviceRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentAideviceResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentAideviceResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.aidevice.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentAideviceResponse({}));
  }

  /**
   * @remarks
   * Description: 查询物模型上报数据时间范围
   * Summary: 查询物模型上报数据时间范围
   */
  async queryBlockchainBotIotagentThingmodelrange(request: QueryBlockchainBotIotagentThingmodelrangeRequest): Promise<QueryBlockchainBotIotagentThingmodelrangeResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentThingmodelrangeEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询物模型上报数据时间范围
   * Summary: 查询物模型上报数据时间范围
   */
  async queryBlockchainBotIotagentThingmodelrangeEx(request: QueryBlockchainBotIotagentThingmodelrangeRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentThingmodelrangeResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentThingmodelrangeResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.thingmodelrange.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentThingmodelrangeResponse({}));
  }

  /**
   * @remarks
   * Description: 查询物模型上报数据
   * Summary: 查询物模型上报数据
   */
  async queryBlockchainBotIotagentThingmodeldata(request: QueryBlockchainBotIotagentThingmodeldataRequest): Promise<QueryBlockchainBotIotagentThingmodeldataResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentThingmodeldataEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询物模型上报数据
   * Summary: 查询物模型上报数据
   */
  async queryBlockchainBotIotagentThingmodeldataEx(request: QueryBlockchainBotIotagentThingmodeldataRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentThingmodeldataResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentThingmodeldataResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.thingmodeldata.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentThingmodeldataResponse({}));
  }

  /**
   * @remarks
   * Description: IoT智能体插件签约URL获取接口
   * Summary: IoT智能体插件签约URL获取接口
   */
  async getsignurlBlockchainBotIotagentPlugincontract(request: GetsignurlBlockchainBotIotagentPlugincontractRequest): Promise<GetsignurlBlockchainBotIotagentPlugincontractResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.getsignurlBlockchainBotIotagentPlugincontractEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: IoT智能体插件签约URL获取接口
   * Summary: IoT智能体插件签约URL获取接口
   */
  async getsignurlBlockchainBotIotagentPlugincontractEx(request: GetsignurlBlockchainBotIotagentPlugincontractRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GetsignurlBlockchainBotIotagentPlugincontractResponse> {
    Util.validateModel(request);
    return $tea.cast<GetsignurlBlockchainBotIotagentPlugincontractResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.plugincontract.getsignurl", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GetsignurlBlockchainBotIotagentPlugincontractResponse({}));
  }

  /**
   * @remarks
   * Description: IoT智能体插件签约查询接口
   * Summary: IoT智能体插件签约查询接口
   */
  async queryBlockchainBotIotagentPlugincontract(request: QueryBlockchainBotIotagentPlugincontractRequest): Promise<QueryBlockchainBotIotagentPlugincontractResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentPlugincontractEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: IoT智能体插件签约查询接口
   * Summary: IoT智能体插件签约查询接口
   */
  async queryBlockchainBotIotagentPlugincontractEx(request: QueryBlockchainBotIotagentPlugincontractRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentPlugincontractResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentPlugincontractResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.plugincontract.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentPlugincontractResponse({}));
  }

  /**
   * @remarks
   * Description: 根据tenant获取tenant下的userId
   * Summary: 根据tenant获取tenant下的userId
   */
  async queryBlockchainBotIotagentUserid(request: QueryBlockchainBotIotagentUseridRequest): Promise<QueryBlockchainBotIotagentUseridResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentUseridEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 根据tenant获取tenant下的userId
   * Summary: 根据tenant获取tenant下的userId
   */
  async queryBlockchainBotIotagentUseridEx(request: QueryBlockchainBotIotagentUseridRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentUseridResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentUseridResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.userid.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentUseridResponse({}));
  }

  /**
   * @remarks
   * Description: 根据tenant获取featureId
   * Summary: 根据tenant获取featureId
   */
  async queryBlockchainBotIotagentFeature(request: QueryBlockchainBotIotagentFeatureRequest): Promise<QueryBlockchainBotIotagentFeatureResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentFeatureEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 根据tenant获取featureId
   * Summary: 根据tenant获取featureId
   */
  async queryBlockchainBotIotagentFeatureEx(request: QueryBlockchainBotIotagentFeatureRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentFeatureResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentFeatureResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.feature.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentFeatureResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体创建
   * Summary: 智能体创建
   */
  async createBlockchainBotIotagentAgent(request: CreateBlockchainBotIotagentAgentRequest): Promise<CreateBlockchainBotIotagentAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotagentAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体创建
   * Summary: 智能体创建
   */
  async createBlockchainBotIotagentAgentEx(request: CreateBlockchainBotIotagentAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotagentAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotagentAgentResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agent.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotagentAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体更新
   * Summary: 智能体更新
   */
  async updateBlockchainBotIotagentAgent(request: UpdateBlockchainBotIotagentAgentRequest): Promise<UpdateBlockchainBotIotagentAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotagentAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体更新
   * Summary: 智能体更新
   */
  async updateBlockchainBotIotagentAgentEx(request: UpdateBlockchainBotIotagentAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotagentAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotagentAgentResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agent.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotagentAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体删除
   * Summary: 智能体删除
   */
  async deleteBlockchainBotIotagentAgent(request: DeleteBlockchainBotIotagentAgentRequest): Promise<DeleteBlockchainBotIotagentAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotagentAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体删除
   * Summary: 智能体删除
   */
  async deleteBlockchainBotIotagentAgentEx(request: DeleteBlockchainBotIotagentAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotagentAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotagentAgentResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agent.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotagentAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体列表
   * Summary: 智能体列表
   */
  async listBlockchainBotIotagentAgent(request: ListBlockchainBotIotagentAgentRequest): Promise<ListBlockchainBotIotagentAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotagentAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体列表
   * Summary: 智能体列表
   */
  async listBlockchainBotIotagentAgentEx(request: ListBlockchainBotIotagentAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotagentAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotagentAgentResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agent.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotagentAgentResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体团队创建
   * Summary: 智能体团队创建
   */
  async createBlockchainBotIotagentAgentteam(request: CreateBlockchainBotIotagentAgentteamRequest): Promise<CreateBlockchainBotIotagentAgentteamResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotagentAgentteamEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体团队创建
   * Summary: 智能体团队创建
   */
  async createBlockchainBotIotagentAgentteamEx(request: CreateBlockchainBotIotagentAgentteamRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotagentAgentteamResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotagentAgentteamResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agentteam.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotagentAgentteamResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体团队编辑
   * Summary: 智能体团队编辑
   */
  async updateBlockchainBotIotagentAgentteam(request: UpdateBlockchainBotIotagentAgentteamRequest): Promise<UpdateBlockchainBotIotagentAgentteamResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotagentAgentteamEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体团队编辑
   * Summary: 智能体团队编辑
   */
  async updateBlockchainBotIotagentAgentteamEx(request: UpdateBlockchainBotIotagentAgentteamRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotagentAgentteamResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotagentAgentteamResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agentteam.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotagentAgentteamResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体详情
   * Summary: 智能体详情
   */
  async detailBlockchainBotIotagentAgent(request: DetailBlockchainBotIotagentAgentRequest): Promise<DetailBlockchainBotIotagentAgentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.detailBlockchainBotIotagentAgentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体详情
   * Summary: 智能体详情
   */
  async detailBlockchainBotIotagentAgentEx(request: DetailBlockchainBotIotagentAgentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DetailBlockchainBotIotagentAgentResponse> {
    Util.validateModel(request);
    return $tea.cast<DetailBlockchainBotIotagentAgentResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.agent.detail", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DetailBlockchainBotIotagentAgentResponse({}));
  }

  /**
   * @remarks
   * Description: session创建
   * Summary: session创建
   */
  async createBlockchainBotIotagentSession(request: CreateBlockchainBotIotagentSessionRequest): Promise<CreateBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: session创建
   * Summary: session创建
   */
  async createBlockchainBotIotagentSessionEx(request: CreateBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: seesion名字修改
   * Summary: seesion名字修改
   */
  async renameBlockchainBotIotagentSession(request: RenameBlockchainBotIotagentSessionRequest): Promise<RenameBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.renameBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: seesion名字修改
   * Summary: seesion名字修改
   */
  async renameBlockchainBotIotagentSessionEx(request: RenameBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<RenameBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<RenameBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.rename", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new RenameBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: session删除
   * Summary: session删除
   */
  async deleteBlockchainBotIotagentSession(request: DeleteBlockchainBotIotagentSessionRequest): Promise<DeleteBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: session删除
   * Summary: session删除
   */
  async deleteBlockchainBotIotagentSessionEx(request: DeleteBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: session对话历史
   * Summary: session对话历史
   */
  async historyBlockchainBotIotagentSession(request: HistoryBlockchainBotIotagentSessionRequest): Promise<HistoryBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.historyBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: session对话历史
   * Summary: session对话历史
   */
  async historyBlockchainBotIotagentSessionEx(request: HistoryBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<HistoryBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<HistoryBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.history", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new HistoryBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: session 列表
   * Summary: session 列表
   */
  async listBlockchainBotIotagentSession(request: ListBlockchainBotIotagentSessionRequest): Promise<ListBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: session 列表
   * Summary: session 列表
   */
  async listBlockchainBotIotagentSessionEx(request: ListBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
   * Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
   */
  async chatBlockchainBotIotagentSession(request: ChatBlockchainBotIotagentSessionRequest): Promise<ChatBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.chatBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
   * Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
   */
  async chatBlockchainBotIotagentSessionEx(request: ChatBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ChatBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<ChatBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.chat", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ChatBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 会话打断
   * Summary: 会话打断
   */
  async interruptBlockchainBotIotagentSession(request: InterruptBlockchainBotIotagentSessionRequest): Promise<InterruptBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.interruptBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 会话打断
   * Summary: 会话打断
   */
  async interruptBlockchainBotIotagentSessionEx(request: InterruptBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<InterruptBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<InterruptBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.interrupt", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new InterruptBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 智能体消息/指令推送
   * Summary: 智能体消息/指令推送
   */
  async pushBlockchainBotIotagentMessage(request: PushBlockchainBotIotagentMessageRequest): Promise<PushBlockchainBotIotagentMessageResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.pushBlockchainBotIotagentMessageEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 智能体消息/指令推送
   * Summary: 智能体消息/指令推送
   */
  async pushBlockchainBotIotagentMessageEx(request: PushBlockchainBotIotagentMessageRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<PushBlockchainBotIotagentMessageResponse> {
    Util.validateModel(request);
    return $tea.cast<PushBlockchainBotIotagentMessageResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.message.push", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new PushBlockchainBotIotagentMessageResponse({}));
  }

  /**
   * @remarks
   * Description: 查询智能体消息/指令推送状态
   * Summary: 查询智能体消息/指令推送状态
   */
  async querypushstatusBlockchainBotIotagentMessage(request: QuerypushstatusBlockchainBotIotagentMessageRequest): Promise<QuerypushstatusBlockchainBotIotagentMessageResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.querypushstatusBlockchainBotIotagentMessageEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询智能体消息/指令推送状态
   * Summary: 查询智能体消息/指令推送状态
   */
  async querypushstatusBlockchainBotIotagentMessageEx(request: QuerypushstatusBlockchainBotIotagentMessageRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QuerypushstatusBlockchainBotIotagentMessageResponse> {
    Util.validateModel(request);
    return $tea.cast<QuerypushstatusBlockchainBotIotagentMessageResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.message.querypushstatus", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QuerypushstatusBlockchainBotIotagentMessageResponse({}));
  }

  /**
   * @remarks
   * Description: session下的文件列表
   * Summary: session下的文件列表
   */
  async listfilesBlockchainBotIotagentSession(request: ListfilesBlockchainBotIotagentSessionRequest): Promise<ListfilesBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listfilesBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: session下的文件列表
   * Summary: session下的文件列表
   */
  async listfilesBlockchainBotIotagentSessionEx(request: ListfilesBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListfilesBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<ListfilesBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.listfiles", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListfilesBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 文件下载
   * Summary: 文件下载
   */
  async fliedownloadBlockchainBotIotagentSession(request: FliedownloadBlockchainBotIotagentSessionRequest): Promise<FliedownloadBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.fliedownloadBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 文件下载
   * Summary: 文件下载
   */
  async fliedownloadBlockchainBotIotagentSessionEx(request: FliedownloadBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<FliedownloadBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<FliedownloadBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.fliedownload", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new FliedownloadBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 文件预览
   * Summary: 文件预览
   */
  async filepreviewBlockchainBotIotagentSession(request: FilepreviewBlockchainBotIotagentSessionRequest): Promise<FilepreviewBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.filepreviewBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 文件预览
   * Summary: 文件预览
   */
  async filepreviewBlockchainBotIotagentSessionEx(request: FilepreviewBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<FilepreviewBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<FilepreviewBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.filepreview", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new FilepreviewBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 插件接口
   * Summary: 插件接口
   */
  async pushBlockchainBotIotagentAudioscribe(request: PushBlockchainBotIotagentAudioscribeRequest): Promise<PushBlockchainBotIotagentAudioscribeResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.pushBlockchainBotIotagentAudioscribeEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 插件接口
   * Summary: 插件接口
   */
  async pushBlockchainBotIotagentAudioscribeEx(request: PushBlockchainBotIotagentAudioscribeRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<PushBlockchainBotIotagentAudioscribeResponse> {
    if (!Util.isUnset(request.fileObject)) {
      let uploadReq = new CreateAntcloudGatewayxFileUploadRequest({
        authToken: request.authToken,
        apiCode: "blockchain.bot.iotagent.audioscribe.push",
        fileName: request.fileObjectName,
      });
      let uploadResp = await this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
      if (!AntchainUtil.isSuccess(uploadResp.resultCode, "ok")) {
        let pushBlockchainBotIotagentAudioscribeResponse = new PushBlockchainBotIotagentAudioscribeResponse({
          reqMsgId: uploadResp.reqMsgId,
          resultCode: uploadResp.resultCode,
          resultMsg: uploadResp.resultMsg,
        });
        return pushBlockchainBotIotagentAudioscribeResponse;
      }

      let uploadHeaders = AntchainUtil.parseUploadHeaders(uploadResp.uploadHeaders);
      await AntchainUtil.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
      request.fileId = uploadResp.fileId;
      request.fileObject = null;
    }

    Util.validateModel(request);
    return $tea.cast<PushBlockchainBotIotagentAudioscribeResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.audioscribe.push", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new PushBlockchainBotIotagentAudioscribeResponse({}));
  }

  /**
   * @remarks
   * Description: 插件通用HTTP接口
   * Summary: 插件通用HTTP接口
   */
  async execBlockchainBotIotagentPlugin(request: ExecBlockchainBotIotagentPluginRequest): Promise<ExecBlockchainBotIotagentPluginResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.execBlockchainBotIotagentPluginEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 插件通用HTTP接口
   * Summary: 插件通用HTTP接口
   */
  async execBlockchainBotIotagentPluginEx(request: ExecBlockchainBotIotagentPluginRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ExecBlockchainBotIotagentPluginResponse> {
    Util.validateModel(request);
    return $tea.cast<ExecBlockchainBotIotagentPluginResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.plugin.exec", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ExecBlockchainBotIotagentPluginResponse({}));
  }

  /**
   * @remarks
   * Description: 文件上传
   * Summary: 文件上传
   */
  async pushBlockchainBotIotagentWorkspace(request: PushBlockchainBotIotagentWorkspaceRequest): Promise<PushBlockchainBotIotagentWorkspaceResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.pushBlockchainBotIotagentWorkspaceEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 文件上传
   * Summary: 文件上传
   */
  async pushBlockchainBotIotagentWorkspaceEx(request: PushBlockchainBotIotagentWorkspaceRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<PushBlockchainBotIotagentWorkspaceResponse> {
    Util.validateModel(request);
    return $tea.cast<PushBlockchainBotIotagentWorkspaceResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.workspace.push", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new PushBlockchainBotIotagentWorkspaceResponse({}));
  }

  /**
   * @remarks
   * Description: 文件上传确认
   * Summary: 文件上传确认
   */
  async confirmBlockchainBotIotagentWorkspace(request: ConfirmBlockchainBotIotagentWorkspaceRequest): Promise<ConfirmBlockchainBotIotagentWorkspaceResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.confirmBlockchainBotIotagentWorkspaceEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 文件上传确认
   * Summary: 文件上传确认
   */
  async confirmBlockchainBotIotagentWorkspaceEx(request: ConfirmBlockchainBotIotagentWorkspaceRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ConfirmBlockchainBotIotagentWorkspaceResponse> {
    Util.validateModel(request);
    return $tea.cast<ConfirmBlockchainBotIotagentWorkspaceResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.workspace.confirm", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ConfirmBlockchainBotIotagentWorkspaceResponse({}));
  }

  /**
   * @remarks
   * Description: 查询设备的云音乐登录状态及用户/VIP 信息。
   * Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
   */
  async statusBlockchainBotIotagentMusic(request: StatusBlockchainBotIotagentMusicRequest): Promise<StatusBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.statusBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询设备的云音乐登录状态及用户/VIP 信息。
   * Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
   */
  async statusBlockchainBotIotagentMusicEx(request: StatusBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StatusBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<StatusBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.status", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StatusBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
   * Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
   */
  async loginurlBlockchainBotIotagentMusic(request: LoginurlBlockchainBotIotagentMusicRequest): Promise<LoginurlBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.loginurlBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
   * Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
   */
  async loginurlBlockchainBotIotagentMusicEx(request: LoginurlBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<LoginurlBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<LoginurlBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.loginurl", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new LoginurlBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 查询云音乐播放历史
   * Summary: 查询云音乐播放历史
   */
  async playhistoryBlockchainBotIotagentMusic(request: PlayhistoryBlockchainBotIotagentMusicRequest): Promise<PlayhistoryBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.playhistoryBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询云音乐播放历史
   * Summary: 查询云音乐播放历史
   */
  async playhistoryBlockchainBotIotagentMusicEx(request: PlayhistoryBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<PlayhistoryBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<PlayhistoryBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.playhistory", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new PlayhistoryBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 分页查询红心歌曲
   * Summary: 分页查询红心歌曲
   */
  async favoritesBlockchainBotIotagentMusic(request: FavoritesBlockchainBotIotagentMusicRequest): Promise<FavoritesBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.favoritesBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 分页查询红心歌曲
   * Summary: 分页查询红心歌曲
   */
  async favoritesBlockchainBotIotagentMusicEx(request: FavoritesBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<FavoritesBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<FavoritesBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.favorites", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new FavoritesBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 查询指定歌曲的歌词。
   * Summary: 查询指定歌曲的歌词。
   */
  async lyricsBlockchainBotIotagentMusic(request: LyricsBlockchainBotIotagentMusicRequest): Promise<LyricsBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.lyricsBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询指定歌曲的歌词。
   * Summary: 查询指定歌曲的歌词。
   */
  async lyricsBlockchainBotIotagentMusicEx(request: LyricsBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<LyricsBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<LyricsBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.lyrics", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new LyricsBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 对一首歌进行红心/取消红心操作。
   * Summary: 对一首歌进行红心/取消红心操作。
   */
  async likeBlockchainBotIotagentMusic(request: LikeBlockchainBotIotagentMusicRequest): Promise<LikeBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.likeBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 对一首歌进行红心/取消红心操作。
   * Summary: 对一首歌进行红心/取消红心操作。
   */
  async likeBlockchainBotIotagentMusicEx(request: LikeBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<LikeBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<LikeBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.like", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new LikeBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 退出云音乐登录，清理 token
   * Summary: 退出云音乐登录，清理 token
   */
  async logoutBlockchainBotIotagentMusic(request: LogoutBlockchainBotIotagentMusicRequest): Promise<LogoutBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.logoutBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 退出云音乐登录，清理 token
   * Summary: 退出云音乐登录，清理 token
   */
  async logoutBlockchainBotIotagentMusicEx(request: LogoutBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<LogoutBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<LogoutBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.logout", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new LogoutBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 云音乐回调接口
   * Summary: 云音乐回调接口
   */
  async callbackBlockchainBotIotagentMusic(request: CallbackBlockchainBotIotagentMusicRequest): Promise<CallbackBlockchainBotIotagentMusicResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.callbackBlockchainBotIotagentMusicEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 云音乐回调接口
   * Summary: 云音乐回调接口
   */
  async callbackBlockchainBotIotagentMusicEx(request: CallbackBlockchainBotIotagentMusicRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CallbackBlockchainBotIotagentMusicResponse> {
    Util.validateModel(request);
    return $tea.cast<CallbackBlockchainBotIotagentMusicResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.music.callback", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CallbackBlockchainBotIotagentMusicResponse({}));
  }

  /**
   * @remarks
   * Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
   * Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
   */
  async usageBlockchainBotIotagentSession(request: UsageBlockchainBotIotagentSessionRequest): Promise<UsageBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.usageBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
   * Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
   */
  async usageBlockchainBotIotagentSessionEx(request: UsageBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UsageBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<UsageBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.usage", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UsageBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 会话上下文处理操作
   * Summary: 会话上下文处理操作
   */
  async actionBlockchainBotIotagentSessioncontext(request: ActionBlockchainBotIotagentSessioncontextRequest): Promise<ActionBlockchainBotIotagentSessioncontextResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.actionBlockchainBotIotagentSessioncontextEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 会话上下文处理操作
   * Summary: 会话上下文处理操作
   */
  async actionBlockchainBotIotagentSessioncontextEx(request: ActionBlockchainBotIotagentSessioncontextRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ActionBlockchainBotIotagentSessioncontextResponse> {
    Util.validateModel(request);
    return $tea.cast<ActionBlockchainBotIotagentSessioncontextResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.sessioncontext.action", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ActionBlockchainBotIotagentSessioncontextResponse({}));
  }

  /**
   * @remarks
   * Description: 查询上下文压缩操作结果
   * Summary: 查询上下文压缩操作结果
   */
  async queryBlockchainBotIotagentSessioncontextaction(request: QueryBlockchainBotIotagentSessioncontextactionRequest): Promise<QueryBlockchainBotIotagentSessioncontextactionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotIotagentSessioncontextactionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询上下文压缩操作结果
   * Summary: 查询上下文压缩操作结果
   */
  async queryBlockchainBotIotagentSessioncontextactionEx(request: QueryBlockchainBotIotagentSessioncontextactionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotIotagentSessioncontextactionResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotIotagentSessioncontextactionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.sessioncontextaction.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotIotagentSessioncontextactionResponse({}));
  }

  /**
   * @remarks
   * Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
   * Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
   */
  async queryBlockchainBotAgentDailysummary(request: QueryBlockchainBotAgentDailysummaryRequest): Promise<QueryBlockchainBotAgentDailysummaryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.queryBlockchainBotAgentDailysummaryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
   * Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
   */
  async queryBlockchainBotAgentDailysummaryEx(request: QueryBlockchainBotAgentDailysummaryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QueryBlockchainBotAgentDailysummaryResponse> {
    Util.validateModel(request);
    return $tea.cast<QueryBlockchainBotAgentDailysummaryResponse>(await this.doRequest("1.0", "blockchain.bot.agent.dailysummary.query", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QueryBlockchainBotAgentDailysummaryResponse({}));
  }

  /**
   * @remarks
   * Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
   * Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
   */
  async generateBlockchainBotAgentDailysummary(request: GenerateBlockchainBotAgentDailysummaryRequest): Promise<GenerateBlockchainBotAgentDailysummaryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.generateBlockchainBotAgentDailysummaryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
   * Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
   */
  async generateBlockchainBotAgentDailysummaryEx(request: GenerateBlockchainBotAgentDailysummaryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<GenerateBlockchainBotAgentDailysummaryResponse> {
    Util.validateModel(request);
    return $tea.cast<GenerateBlockchainBotAgentDailysummaryResponse>(await this.doRequest("1.0", "blockchain.bot.agent.dailysummary.generate", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new GenerateBlockchainBotAgentDailysummaryResponse({}));
  }

  /**
   * @remarks
   * Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
   * Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
   */
  async trajectoryBlockchainBotIotagentSession(request: TrajectoryBlockchainBotIotagentSessionRequest): Promise<TrajectoryBlockchainBotIotagentSessionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.trajectoryBlockchainBotIotagentSessionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
   * Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
   */
  async trajectoryBlockchainBotIotagentSessionEx(request: TrajectoryBlockchainBotIotagentSessionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<TrajectoryBlockchainBotIotagentSessionResponse> {
    Util.validateModel(request);
    return $tea.cast<TrajectoryBlockchainBotIotagentSessionResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.trajectory", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new TrajectoryBlockchainBotIotagentSessionResponse({}));
  }

  /**
   * @remarks
   * Description: 查询单轮/操作的执行步骤详情，展开执行树
   * Summary: 查询单轮/操作的执行步骤详情，展开执行树
   */
  async stepsBlockchainBotIotagentSessionTrajectory(request: StepsBlockchainBotIotagentSessionTrajectoryRequest): Promise<StepsBlockchainBotIotagentSessionTrajectoryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.stepsBlockchainBotIotagentSessionTrajectoryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 查询单轮/操作的执行步骤详情，展开执行树
   * Summary: 查询单轮/操作的执行步骤详情，展开执行树
   */
  async stepsBlockchainBotIotagentSessionTrajectoryEx(request: StepsBlockchainBotIotagentSessionTrajectoryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StepsBlockchainBotIotagentSessionTrajectoryResponse> {
    Util.validateModel(request);
    return $tea.cast<StepsBlockchainBotIotagentSessionTrajectoryResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.trajectory.steps", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StepsBlockchainBotIotagentSessionTrajectoryResponse({}));
  }

  /**
   * @remarks
   * Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
   * Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
   */
  async uploadurlBlockchainBotIotagentFiles(request: UploadurlBlockchainBotIotagentFilesRequest): Promise<UploadurlBlockchainBotIotagentFilesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.uploadurlBlockchainBotIotagentFilesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
   * Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
   */
  async uploadurlBlockchainBotIotagentFilesEx(request: UploadurlBlockchainBotIotagentFilesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UploadurlBlockchainBotIotagentFilesResponse> {
    Util.validateModel(request);
    return $tea.cast<UploadurlBlockchainBotIotagentFilesResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.files.uploadurl", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UploadurlBlockchainBotIotagentFilesResponse({}));
  }

  /**
   * @remarks
   * Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
   * Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
   */
  async confirmBlockchainBotIotagentFiles(request: ConfirmBlockchainBotIotagentFilesRequest): Promise<ConfirmBlockchainBotIotagentFilesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.confirmBlockchainBotIotagentFilesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
   * Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
   */
  async confirmBlockchainBotIotagentFilesEx(request: ConfirmBlockchainBotIotagentFilesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ConfirmBlockchainBotIotagentFilesResponse> {
    Util.validateModel(request);
    return $tea.cast<ConfirmBlockchainBotIotagentFilesResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.files.confirm", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ConfirmBlockchainBotIotagentFilesResponse({}));
  }

  /**
   * @remarks
   * Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
   * Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
   */
  async fileurlBlockchainBotIotagentFiles(request: FileurlBlockchainBotIotagentFilesRequest): Promise<FileurlBlockchainBotIotagentFilesResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.fileurlBlockchainBotIotagentFilesEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
   * Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
   */
  async fileurlBlockchainBotIotagentFilesEx(request: FileurlBlockchainBotIotagentFilesRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<FileurlBlockchainBotIotagentFilesResponse> {
    Util.validateModel(request);
    return $tea.cast<FileurlBlockchainBotIotagentFilesResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.files.fileurl", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new FileurlBlockchainBotIotagentFilesResponse({}));
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
   * Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
   */
  async mountBlockchainBotIotagentKb(request: MountBlockchainBotIotagentKbRequest): Promise<MountBlockchainBotIotagentKbResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.mountBlockchainBotIotagentKbEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
   * Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
   */
  async mountBlockchainBotIotagentKbEx(request: MountBlockchainBotIotagentKbRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<MountBlockchainBotIotagentKbResponse> {
    Util.validateModel(request);
    return $tea.cast<MountBlockchainBotIotagentKbResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.kb.mount", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new MountBlockchainBotIotagentKbResponse({}));
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
   * Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
   */
  async unmountBlockchainBotIotagentKb(request: UnmountBlockchainBotIotagentKbRequest): Promise<UnmountBlockchainBotIotagentKbResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.unmountBlockchainBotIotagentKbEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
   * Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
   */
  async unmountBlockchainBotIotagentKbEx(request: UnmountBlockchainBotIotagentKbRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UnmountBlockchainBotIotagentKbResponse> {
    Util.validateModel(request);
    return $tea.cast<UnmountBlockchainBotIotagentKbResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.kb.unmount", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UnmountBlockchainBotIotagentKbResponse({}));
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
   * Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
   */
  async listBlockchainBotIotagentKb(request: ListBlockchainBotIotagentKbRequest): Promise<ListBlockchainBotIotagentKbResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotagentKbEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
   * Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
   */
  async listBlockchainBotIotagentKbEx(request: ListBlockchainBotIotagentKbRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotagentKbResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotagentKbResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.kb.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotagentKbResponse({}));
  }

  /**
   * @remarks
   * Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
   * Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
   */
  async listBlockchainBotIotagentModel(request: ListBlockchainBotIotagentModelRequest): Promise<ListBlockchainBotIotagentModelResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotagentModelEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
   * Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
   */
  async listBlockchainBotIotagentModelEx(request: ListBlockchainBotIotagentModelRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotagentModelResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotagentModelResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.model.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotagentModelResponse({}));
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
   * Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
   */
  async updateBlockchainBotIotagentTask(request: UpdateBlockchainBotIotagentTaskRequest): Promise<UpdateBlockchainBotIotagentTaskResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotagentTaskEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
   * Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
   */
  async updateBlockchainBotIotagentTaskEx(request: UpdateBlockchainBotIotagentTaskRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotagentTaskResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotagentTaskResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.task.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotagentTaskResponse({}));
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
   * Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
   */
  async deleteBlockchainBotIotagentTask(request: DeleteBlockchainBotIotagentTaskRequest): Promise<DeleteBlockchainBotIotagentTaskResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotagentTaskEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
   * Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
   */
  async deleteBlockchainBotIotagentTaskEx(request: DeleteBlockchainBotIotagentTaskRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotagentTaskResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotagentTaskResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.task.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotagentTaskResponse({}));
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
   * Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
   */
  async listBlockchainBotIotagentTask(request: ListBlockchainBotIotagentTaskRequest): Promise<ListBlockchainBotIotagentTaskResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotagentTaskEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
   * Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
   */
  async listBlockchainBotIotagentTaskEx(request: ListBlockchainBotIotagentTaskRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotagentTaskResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotagentTaskResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.task.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotagentTaskResponse({}));
  }

  /**
   * @remarks
   * Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
   * Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
   */
  async usageBlockchainBotIotagentSessionTurn(request: UsageBlockchainBotIotagentSessionTurnRequest): Promise<UsageBlockchainBotIotagentSessionTurnResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.usageBlockchainBotIotagentSessionTurnEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
   * Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
   */
  async usageBlockchainBotIotagentSessionTurnEx(request: UsageBlockchainBotIotagentSessionTurnRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UsageBlockchainBotIotagentSessionTurnResponse> {
    Util.validateModel(request);
    return $tea.cast<UsageBlockchainBotIotagentSessionTurnResponse>(await this.doRequest("1.0", "blockchain.bot.iotagent.session.turn.usage", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UsageBlockchainBotIotagentSessionTurnResponse({}));
  }

  /**
   * @remarks
   * Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
   * Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
   */
  async querycontractBlockchainBotAiotdatalinkAntfinanceassistant(request: QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest): Promise<QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.querycontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
   * Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
   */
  async querycontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request: QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    Util.validateModel(request);
    return $tea.cast<QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse>(await this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.querycontract", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse({}));
  }

  /**
   * @remarks
   * Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
   * Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
   */
  async signcontractBlockchainBotAiotdatalinkAntfinanceassistant(request: SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest): Promise<SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.signcontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
   * Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
   */
  async signcontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request: SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    Util.validateModel(request);
    return $tea.cast<SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse>(await this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.signcontract", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse({}));
  }

  /**
   * @remarks
   * Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   * Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   */
  async chatBlockchainBotAiotdatalinkAntfinanceassistant(request: ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest): Promise<ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.chatBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   * Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   */
  async chatBlockchainBotAiotdatalinkAntfinanceassistantEx(request: ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    Util.validateModel(request);
    return $tea.cast<ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse>(await this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.chat", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse({}));
  }

  /**
   * @remarks
   * Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   * Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   */
  async streamchatBlockchainBotAiotdatalinkAntfinanceassistant(request: StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest): Promise<StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.streamchatBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   * Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
   */
  async streamchatBlockchainBotAiotdatalinkAntfinanceassistantEx(request: StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse> {
    Util.validateModel(request);
    return $tea.cast<StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse>(await this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.streamchat", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse({}));
  }

  /**
   * @remarks
   * Description: P01 创建产品，一次性返回明文产品密钥
   * Summary: P01 创建产品，一次性返回明文产品密钥
   */
  async createBlockchainBotIotsuccessProduct(request: CreateBlockchainBotIotsuccessProductRequest): Promise<CreateBlockchainBotIotsuccessProductResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotsuccessProductEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: P01 创建产品，一次性返回明文产品密钥
   * Summary: P01 创建产品，一次性返回明文产品密钥
   */
  async createBlockchainBotIotsuccessProductEx(request: CreateBlockchainBotIotsuccessProductRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotsuccessProductResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotsuccessProductResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotsuccessProductResponse({}));
  }

  /**
   * @remarks
   * Description: P02 产品详情，不含产品密钥
   * Summary: P02 产品详情，不含产品密钥
   */
  async detailBlockchainBotIotsuccessProduct(request: DetailBlockchainBotIotsuccessProductRequest): Promise<DetailBlockchainBotIotsuccessProductResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.detailBlockchainBotIotsuccessProductEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: P02 产品详情，不含产品密钥
   * Summary: P02 产品详情，不含产品密钥
   */
  async detailBlockchainBotIotsuccessProductEx(request: DetailBlockchainBotIotsuccessProductRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DetailBlockchainBotIotsuccessProductResponse> {
    Util.validateModel(request);
    return $tea.cast<DetailBlockchainBotIotsuccessProductResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.detail", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DetailBlockchainBotIotsuccessProductResponse({}));
  }

  /**
   * @remarks
   * Description: P03 更新产品，至少一个可更新字段
   * Summary: P03 更新产品，至少一个可更新字段
   */
  async updateBlockchainBotIotsuccessProduct(request: UpdateBlockchainBotIotsuccessProductRequest): Promise<UpdateBlockchainBotIotsuccessProductResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotsuccessProductEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: P03 更新产品，至少一个可更新字段
   * Summary: P03 更新产品，至少一个可更新字段
   */
  async updateBlockchainBotIotsuccessProductEx(request: UpdateBlockchainBotIotsuccessProductRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotsuccessProductResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotsuccessProductResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotsuccessProductResponse({}));
  }

  /**
   * @remarks
   * Description: P04 当前租户产品列表
   * Summary: P04 当前租户产品列表
   */
  async listBlockchainBotIotsuccessProduct(request: ListBlockchainBotIotsuccessProductRequest): Promise<ListBlockchainBotIotsuccessProductResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: P04 当前租户产品列表
   * Summary: P04 当前租户产品列表
   */
  async listBlockchainBotIotsuccessProductEx(request: ListBlockchainBotIotsuccessProductRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductResponse({}));
  }

  /**
   * @remarks
   * Description: P05 可选品类与服务形态、入网及激活组合
   * Summary: P05 可选品类与服务形态、入网及激活组合
   */
  async listBlockchainBotIotsuccessProductCategory(request: ListBlockchainBotIotsuccessProductCategoryRequest): Promise<ListBlockchainBotIotsuccessProductCategoryResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductCategoryEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: P05 可选品类与服务形态、入网及激活组合
   * Summary: P05 可选品类与服务形态、入网及激活组合
   */
  async listBlockchainBotIotsuccessProductCategoryEx(request: ListBlockchainBotIotsuccessProductCategoryRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductCategoryResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductCategoryResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.category.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductCategoryResponse({}));
  }

  /**
   * @remarks
   * Description: T01 只读全局模板基线
   * Summary: T01 只读全局模板基线
   */
  async listBlockchainBotIotsuccessProductTemplateGlobal(request: ListBlockchainBotIotsuccessProductTemplateGlobalRequest): Promise<ListBlockchainBotIotsuccessProductTemplateGlobalResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductTemplateGlobalEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T01 只读全局模板基线
   * Summary: T01 只读全局模板基线
   */
  async listBlockchainBotIotsuccessProductTemplateGlobalEx(request: ListBlockchainBotIotsuccessProductTemplateGlobalRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductTemplateGlobalResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductTemplateGlobalResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.global.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductTemplateGlobalResponse({}));
  }

  /**
   * @remarks
   * Description: T02 从零或全局模板创建产品模板
   * Summary: T02 从零或全局模板创建产品模板
   */
  async createBlockchainBotIotsuccessProductTemplate(request: CreateBlockchainBotIotsuccessProductTemplateRequest): Promise<CreateBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T02 从零或全局模板创建产品模板
   * Summary: T02 从零或全局模板创建产品模板
   */
  async createBlockchainBotIotsuccessProductTemplateEx(request: CreateBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T03 产品模板列表与默认标记
   * Summary: T03 产品模板列表与默认标记
   */
  async listBlockchainBotIotsuccessProductTemplate(request: ListBlockchainBotIotsuccessProductTemplateRequest): Promise<ListBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T03 产品模板列表与默认标记
   * Summary: T03 产品模板列表与默认标记
   */
  async listBlockchainBotIotsuccessProductTemplateEx(request: ListBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T04 模板全部配置
   * Summary: T04 模板全部配置
   */
  async detailBlockchainBotIotsuccessProductTemplate(request: DetailBlockchainBotIotsuccessProductTemplateRequest): Promise<DetailBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.detailBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T04 模板全部配置
   * Summary: T04 模板全部配置
   */
  async detailBlockchainBotIotsuccessProductTemplateEx(request: DetailBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DetailBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<DetailBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.detail", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DetailBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T05 更新模板语言、音色、角色、模型及语音参数
   * Summary: T05 更新模板语言、音色、角色、模型及语音参数
   */
  async updateBlockchainBotIotsuccessProductTemplate(request: UpdateBlockchainBotIotsuccessProductTemplateRequest): Promise<UpdateBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T05 更新模板语言、音色、角色、模型及语音参数
   * Summary: T05 更新模板语言、音色、角色、模型及语音参数
   */
  async updateBlockchainBotIotsuccessProductTemplateEx(request: UpdateBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T06 默认模板需先切换，最后一个模板不可删
   * Summary: T06 默认模板需先切换，最后一个模板不可删
   */
  async deleteBlockchainBotIotsuccessProductTemplate(request: DeleteBlockchainBotIotsuccessProductTemplateRequest): Promise<DeleteBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T06 默认模板需先切换，最后一个模板不可删
   * Summary: T06 默认模板需先切换，最后一个模板不可删
   */
  async deleteBlockchainBotIotsuccessProductTemplateEx(request: DeleteBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T07 设置唯一默认，只影响新激活设备
   * Summary: T07 设置唯一默认，只影响新激活设备
   */
  async defaultBlockchainBotIotsuccessProductTemplate(request: DefaultBlockchainBotIotsuccessProductTemplateRequest): Promise<DefaultBlockchainBotIotsuccessProductTemplateResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.defaultBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T07 设置唯一默认，只影响新激活设备
   * Summary: T07 设置唯一默认，只影响新激活设备
   */
  async defaultBlockchainBotIotsuccessProductTemplateEx(request: DefaultBlockchainBotIotsuccessProductTemplateRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DefaultBlockchainBotIotsuccessProductTemplateResponse> {
    Util.validateModel(request);
    return $tea.cast<DefaultBlockchainBotIotsuccessProductTemplateResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.default", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DefaultBlockchainBotIotsuccessProductTemplateResponse({}));
  }

  /**
   * @remarks
   * Description: T08 按语言筛选可选音色
   * Summary: T08 按语言筛选可选音色
   */
  async listBlockchainBotIotsuccessProductVoice(request: ListBlockchainBotIotsuccessProductVoiceRequest): Promise<ListBlockchainBotIotsuccessProductVoiceResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductVoiceEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T08 按语言筛选可选音色
   * Summary: T08 按语言筛选可选音色
   */
  async listBlockchainBotIotsuccessProductVoiceEx(request: ListBlockchainBotIotsuccessProductVoiceRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductVoiceResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductVoiceResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.voice.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductVoiceResponse({}));
  }

  /**
   * @remarks
   * Description: T09 按产品授权和地区筛选模型
   * Summary: T09 按产品授权和地区筛选模型
   */
  async listBlockchainBotIotsuccessProductModel(request: ListBlockchainBotIotsuccessProductModelRequest): Promise<ListBlockchainBotIotsuccessProductModelResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductModelEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: T09 按产品授权和地区筛选模型
   * Summary: T09 按产品授权和地区筛选模型
   */
  async listBlockchainBotIotsuccessProductModelEx(request: ListBlockchainBotIotsuccessProductModelRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductModelResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductModelResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.model.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductModelResponse({}));
  }

  /**
   * @remarks
   * Description: G01 官方、本租户及显式授权插件目录
   * Summary: G01 官方、本租户及显式授权插件目录
   */
  async listBlockchainBotIotsuccessProductPluginStore(request: ListBlockchainBotIotsuccessProductPluginStoreRequest): Promise<ListBlockchainBotIotsuccessProductPluginStoreResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductPluginStoreEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G01 官方、本租户及显式授权插件目录
   * Summary: G01 官方、本租户及显式授权插件目录
   */
  async listBlockchainBotIotsuccessProductPluginStoreEx(request: ListBlockchainBotIotsuccessProductPluginStoreRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductPluginStoreResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductPluginStoreResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.store.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductPluginStoreResponse({}));
  }

  /**
   * @remarks
   * Description: G02 产品已绑定插件与生效状态
   * Summary: G02 产品已绑定插件与生效状态
   */
  async listBlockchainBotIotsuccessProductPluginBinding(request: ListBlockchainBotIotsuccessProductPluginBindingRequest): Promise<ListBlockchainBotIotsuccessProductPluginBindingResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductPluginBindingEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G02 产品已绑定插件与生效状态
   * Summary: G02 产品已绑定插件与生效状态
   */
  async listBlockchainBotIotsuccessProductPluginBindingEx(request: ListBlockchainBotIotsuccessProductPluginBindingRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductPluginBindingResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductPluginBindingResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.binding.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductPluginBindingResponse({}));
  }

  /**
   * @remarks
   * Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
   * Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
   */
  async bindBlockchainBotIotsuccessProductPlugin(request: BindBlockchainBotIotsuccessProductPluginRequest): Promise<BindBlockchainBotIotsuccessProductPluginResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.bindBlockchainBotIotsuccessProductPluginEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
   * Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
   */
  async bindBlockchainBotIotsuccessProductPluginEx(request: BindBlockchainBotIotsuccessProductPluginRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<BindBlockchainBotIotsuccessProductPluginResponse> {
    Util.validateModel(request);
    return $tea.cast<BindBlockchainBotIotsuccessProductPluginResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.bind", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new BindBlockchainBotIotsuccessProductPluginResponse({}));
  }

  /**
   * @remarks
   * Description: G04 高风险解绑，必须显式confirm=true
   * Summary: G04 高风险解绑，必须显式confirm=true
   */
  async unbindBlockchainBotIotsuccessProductPlugin(request: UnbindBlockchainBotIotsuccessProductPluginRequest): Promise<UnbindBlockchainBotIotsuccessProductPluginResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.unbindBlockchainBotIotsuccessProductPluginEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G04 高风险解绑，必须显式confirm=true
   * Summary: G04 高风险解绑，必须显式confirm=true
   */
  async unbindBlockchainBotIotsuccessProductPluginEx(request: UnbindBlockchainBotIotsuccessProductPluginRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UnbindBlockchainBotIotsuccessProductPluginResponse> {
    Util.validateModel(request);
    return $tea.cast<UnbindBlockchainBotIotsuccessProductPluginResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.unbind", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UnbindBlockchainBotIotsuccessProductPluginResponse({}));
  }

  /**
   * @remarks
   * Description: G05 上传并解析Skill包，返回现有插件创建结果
   * Summary: G05 上传并解析Skill包，返回现有插件创建结果
   */
  async uploadBlockchainBotIotsuccessProductSkill(request: UploadBlockchainBotIotsuccessProductSkillRequest): Promise<UploadBlockchainBotIotsuccessProductSkillResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.uploadBlockchainBotIotsuccessProductSkillEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G05 上传并解析Skill包，返回现有插件创建结果
   * Summary: G05 上传并解析Skill包，返回现有插件创建结果
   */
  async uploadBlockchainBotIotsuccessProductSkillEx(request: UploadBlockchainBotIotsuccessProductSkillRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UploadBlockchainBotIotsuccessProductSkillResponse> {
    Util.validateModel(request);
    return $tea.cast<UploadBlockchainBotIotsuccessProductSkillResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.skill.upload", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UploadBlockchainBotIotsuccessProductSkillResponse({}));
  }

  /**
   * @remarks
   * Description: G06 按pluginId查询已有Skill资产状态
   * Summary: G06 按pluginId查询已有Skill资产状态
   */
  async statusBlockchainBotIotsuccessProductSkill(request: StatusBlockchainBotIotsuccessProductSkillRequest): Promise<StatusBlockchainBotIotsuccessProductSkillResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.statusBlockchainBotIotsuccessProductSkillEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G06 按pluginId查询已有Skill资产状态
   * Summary: G06 按pluginId查询已有Skill资产状态
   */
  async statusBlockchainBotIotsuccessProductSkillEx(request: StatusBlockchainBotIotsuccessProductSkillRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StatusBlockchainBotIotsuccessProductSkillResponse> {
    Util.validateModel(request);
    return $tea.cast<StatusBlockchainBotIotsuccessProductSkillResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.skill.status", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StatusBlockchainBotIotsuccessProductSkillResponse({}));
  }

  /**
   * @remarks
   * Description: G07 创建MCP站点，保存前校验
   * Summary: G07 创建MCP站点，保存前校验
   */
  async createBlockchainBotIotsuccessProductMcp(request: CreateBlockchainBotIotsuccessProductMcpRequest): Promise<CreateBlockchainBotIotsuccessProductMcpResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotsuccessProductMcpEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G07 创建MCP站点，保存前校验
   * Summary: G07 创建MCP站点，保存前校验
   */
  async createBlockchainBotIotsuccessProductMcpEx(request: CreateBlockchainBotIotsuccessProductMcpRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotsuccessProductMcpResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotsuccessProductMcpResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotsuccessProductMcpResponse({}));
  }

  /**
   * @remarks
   * Description: G08 更新本租户MCP，headers整体替换，省略保持
   * Summary: G08 更新本租户MCP，headers整体替换，省略保持
   */
  async updateBlockchainBotIotsuccessProductMcp(request: UpdateBlockchainBotIotsuccessProductMcpRequest): Promise<UpdateBlockchainBotIotsuccessProductMcpResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotsuccessProductMcpEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G08 更新本租户MCP，headers整体替换，省略保持
   * Summary: G08 更新本租户MCP，headers整体替换，省略保持
   */
  async updateBlockchainBotIotsuccessProductMcpEx(request: UpdateBlockchainBotIotsuccessProductMcpRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotsuccessProductMcpResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotsuccessProductMcpResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotsuccessProductMcpResponse({}));
  }

  /**
   * @remarks
   * Description: G09 被产品或智能体引用不可删除
   * Summary: G09 被产品或智能体引用不可删除
   */
  async deleteBlockchainBotIotsuccessProductMcp(request: DeleteBlockchainBotIotsuccessProductMcpRequest): Promise<DeleteBlockchainBotIotsuccessProductMcpResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotsuccessProductMcpEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G09 被产品或智能体引用不可删除
   * Summary: G09 被产品或智能体引用不可删除
   */
  async deleteBlockchainBotIotsuccessProductMcpEx(request: DeleteBlockchainBotIotsuccessProductMcpRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotsuccessProductMcpResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotsuccessProductMcpResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotsuccessProductMcpResponse({}));
  }

  /**
   * @remarks
   * Description: G10 校验wss可达与鉴权，不持久化输入
   * Summary: G10 校验wss可达与鉴权，不持久化输入
   */
  async validateBlockchainBotIotsuccessProductMcp(request: ValidateBlockchainBotIotsuccessProductMcpRequest): Promise<ValidateBlockchainBotIotsuccessProductMcpResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.validateBlockchainBotIotsuccessProductMcpEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: G10 校验wss可达与鉴权，不持久化输入
   * Summary: G10 校验wss可达与鉴权，不持久化输入
   */
  async validateBlockchainBotIotsuccessProductMcpEx(request: ValidateBlockchainBotIotsuccessProductMcpRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ValidateBlockchainBotIotsuccessProductMcpResponse> {
    Util.validateModel(request);
    return $tea.cast<ValidateBlockchainBotIotsuccessProductMcpResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.validate", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ValidateBlockchainBotIotsuccessProductMcpResponse({}));
  }

  /**
   * @remarks
   * Description: D01 调用已有设备导入，返回成功/已有/无效名单
   * Summary: D01 调用已有设备导入，返回成功/已有/无效名单
   */
  async importBlockchainBotIotsuccessProductDevice(request: ImportBlockchainBotIotsuccessProductDeviceRequest): Promise<ImportBlockchainBotIotsuccessProductDeviceResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.importBlockchainBotIotsuccessProductDeviceEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: D01 调用已有设备导入，返回成功/已有/无效名单
   * Summary: D01 调用已有设备导入，返回成功/已有/无效名单
   */
  async importBlockchainBotIotsuccessProductDeviceEx(request: ImportBlockchainBotIotsuccessProductDeviceRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ImportBlockchainBotIotsuccessProductDeviceResponse> {
    Util.validateModel(request);
    return $tea.cast<ImportBlockchainBotIotsuccessProductDeviceResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.device.import", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ImportBlockchainBotIotsuccessProductDeviceResponse({}));
  }

  /**
   * @remarks
   * Description: D02 按产品和MAC查询当前注册状态
   * Summary: D02 按产品和MAC查询当前注册状态
   */
  async statusBlockchainBotIotsuccessProductDeviceImport(request: StatusBlockchainBotIotsuccessProductDeviceImportRequest): Promise<StatusBlockchainBotIotsuccessProductDeviceImportResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.statusBlockchainBotIotsuccessProductDeviceImportEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: D02 按产品和MAC查询当前注册状态
   * Summary: D02 按产品和MAC查询当前注册状态
   */
  async statusBlockchainBotIotsuccessProductDeviceImportEx(request: StatusBlockchainBotIotsuccessProductDeviceImportRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StatusBlockchainBotIotsuccessProductDeviceImportResponse> {
    Util.validateModel(request);
    return $tea.cast<StatusBlockchainBotIotsuccessProductDeviceImportResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.device.import.status", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StatusBlockchainBotIotsuccessProductDeviceImportResponse({}));
  }

  /**
   * @remarks
   * Description: K01 创建知识库
   * Summary: K01 创建知识库
   */
  async createBlockchainBotIotsuccessProductKnowledgebase(request: CreateBlockchainBotIotsuccessProductKnowledgebaseRequest): Promise<CreateBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.createBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K01 创建知识库
   * Summary: K01 创建知识库
   */
  async createBlockchainBotIotsuccessProductKnowledgebaseEx(request: CreateBlockchainBotIotsuccessProductKnowledgebaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<CreateBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    Util.validateModel(request);
    return $tea.cast<CreateBlockchainBotIotsuccessProductKnowledgebaseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.create", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new CreateBlockchainBotIotsuccessProductKnowledgebaseResponse({}));
  }

  /**
   * @remarks
   * Description: K02 按名称类型分页
   * Summary: K02 按名称类型分页
   */
  async listBlockchainBotIotsuccessProductKnowledgebase(request: ListBlockchainBotIotsuccessProductKnowledgebaseRequest): Promise<ListBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K02 按名称类型分页
   * Summary: K02 按名称类型分页
   */
  async listBlockchainBotIotsuccessProductKnowledgebaseEx(request: ListBlockchainBotIotsuccessProductKnowledgebaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductKnowledgebaseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductKnowledgebaseResponse({}));
  }

  /**
   * @remarks
   * Description: K03 基本信息、内容统计、关联产品
   * Summary: K03 基本信息、内容统计、关联产品
   */
  async detailBlockchainBotIotsuccessProductKnowledgebase(request: DetailBlockchainBotIotsuccessProductKnowledgebaseRequest): Promise<DetailBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.detailBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K03 基本信息、内容统计、关联产品
   * Summary: K03 基本信息、内容统计、关联产品
   */
  async detailBlockchainBotIotsuccessProductKnowledgebaseEx(request: DetailBlockchainBotIotsuccessProductKnowledgebaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DetailBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    Util.validateModel(request);
    return $tea.cast<DetailBlockchainBotIotsuccessProductKnowledgebaseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.detail", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DetailBlockchainBotIotsuccessProductKnowledgebaseResponse({}));
  }

  /**
   * @remarks
   * Description: K04 更新名称描述
   * Summary: K04 更新名称描述
   */
  async updateBlockchainBotIotsuccessProductKnowledgebase(request: UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest): Promise<UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.updateBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K04 更新名称描述
   * Summary: K04 更新名称描述
   */
  async updateBlockchainBotIotsuccessProductKnowledgebaseEx(request: UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    Util.validateModel(request);
    return $tea.cast<UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.update", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse({}));
  }

  /**
   * @remarks
   * Description: K05 被产品绑定不可删
   * Summary: K05 被产品绑定不可删
   */
  async deleteBlockchainBotIotsuccessProductKnowledgebase(request: DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest): Promise<DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K05 被产品绑定不可删
   * Summary: K05 被产品绑定不可删
   */
  async deleteBlockchainBotIotsuccessProductKnowledgebaseEx(request: DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse({}));
  }

  /**
   * @remarks
   * Description: K06 创建已有知识文档并交给现有解析链
   * Summary: K06 创建已有知识文档并交给现有解析链
   */
  async uploadBlockchainBotIotsuccessProductKnowledgebaseContent(request: UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest): Promise<UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.uploadBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K06 创建已有知识文档并交给现有解析链
   * Summary: K06 创建已有知识文档并交给现有解析链
   */
  async uploadBlockchainBotIotsuccessProductKnowledgebaseContentEx(request: UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    Util.validateModel(request);
    return $tea.cast<UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.upload", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse({}));
  }

  /**
   * @remarks
   * Description: K07 按kbId/docId查询已有文档解析状态
   * Summary: K07 按kbId/docId查询已有文档解析状态
   */
  async statusBlockchainBotIotsuccessProductKnowledgebaseContent(request: StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest): Promise<StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.statusBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K07 按kbId/docId查询已有文档解析状态
   * Summary: K07 按kbId/docId查询已有文档解析状态
   */
  async statusBlockchainBotIotsuccessProductKnowledgebaseContentEx(request: StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    Util.validateModel(request);
    return $tea.cast<StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.status", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse({}));
  }

  /**
   * @remarks
   * Description: K08 调用已有文档删除与索引清理
   * Summary: K08 调用已有文档删除与索引清理
   */
  async deleteBlockchainBotIotsuccessProductKnowledgebaseContent(request: DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest): Promise<DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.deleteBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K08 调用已有文档删除与索引清理
   * Summary: K08 调用已有文档删除与索引清理
   */
  async deleteBlockchainBotIotsuccessProductKnowledgebaseContentEx(request: DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    Util.validateModel(request);
    return $tea.cast<DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.delete", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse({}));
  }

  /**
   * @remarks
   * Description: K09 关键词、意图、实体组合触发
   * Summary: K09 关键词、意图、实体组合触发
   */
  async setBlockchainBotIotsuccessProductKnowledgebaseTrigger(request: SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest): Promise<SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.setBlockchainBotIotsuccessProductKnowledgebaseTriggerEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K09 关键词、意图、实体组合触发
   * Summary: K09 关键词、意图、实体组合触发
   */
  async setBlockchainBotIotsuccessProductKnowledgebaseTriggerEx(request: SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse> {
    Util.validateModel(request);
    return $tea.cast<SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.trigger.set", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse({}));
  }

  /**
   * @remarks
   * Description: K10 已生效版本召回测试
   * Summary: K10 已生效版本召回测试
   */
  async testBlockchainBotIotsuccessProductKnowledgebaseRecall(request: TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest): Promise<TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.testBlockchainBotIotsuccessProductKnowledgebaseRecallEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K10 已生效版本召回测试
   * Summary: K10 已生效版本召回测试
   */
  async testBlockchainBotIotsuccessProductKnowledgebaseRecallEx(request: TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse> {
    Util.validateModel(request);
    return $tea.cast<TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.recall.test", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse({}));
  }

  /**
   * @remarks
   * Description: Q01 License码、激活状态、设备、消耗与剩余
   * Summary: Q01 License码、激活状态、设备、消耗与剩余
   */
  async listBlockchainBotIotsuccessProductLicense(request: ListBlockchainBotIotsuccessProductLicenseRequest): Promise<ListBlockchainBotIotsuccessProductLicenseResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductLicenseEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: Q01 License码、激活状态、设备、消耗与剩余
   * Summary: Q01 License码、激活状态、设备、消耗与剩余
   */
  async listBlockchainBotIotsuccessProductLicenseEx(request: ListBlockchainBotIotsuccessProductLicenseRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductLicenseResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductLicenseResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.license.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductLicenseResponse({}));
  }

  /**
   * @remarks
   * Description: Q02 额度总览，带单位和数据时间
   * Summary: Q02 额度总览，带单位和数据时间
   */
  async overviewBlockchainBotIotsuccessProductQuota(request: OverviewBlockchainBotIotsuccessProductQuotaRequest): Promise<OverviewBlockchainBotIotsuccessProductQuotaResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.overviewBlockchainBotIotsuccessProductQuotaEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: Q02 额度总览，带单位和数据时间
   * Summary: Q02 额度总览，带单位和数据时间
   */
  async overviewBlockchainBotIotsuccessProductQuotaEx(request: OverviewBlockchainBotIotsuccessProductQuotaRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<OverviewBlockchainBotIotsuccessProductQuotaResponse> {
    Util.validateModel(request);
    return $tea.cast<OverviewBlockchainBotIotsuccessProductQuotaResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.quota.overview", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new OverviewBlockchainBotIotsuccessProductQuotaResponse({}));
  }

  /**
   * @remarks
   * Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
   * Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
   */
  async listBlockchainBotIotsuccessProductQuotaConsumption(request: ListBlockchainBotIotsuccessProductQuotaConsumptionRequest): Promise<ListBlockchainBotIotsuccessProductQuotaConsumptionResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductQuotaConsumptionEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
   * Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
   */
  async listBlockchainBotIotsuccessProductQuotaConsumptionEx(request: ListBlockchainBotIotsuccessProductQuotaConsumptionRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductQuotaConsumptionResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductQuotaConsumptionResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.quota.consumption.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductQuotaConsumptionResponse({}));
  }

  /**
   * @remarks
   * Description: D02 按产品和MAC查询当前注册状态
   * Summary: D02 按产品和MAC查询当前注册状态
   */
  async statusBlockchainBotIoaProductDeviceImport(request: StatusBlockchainBotIoaProductDeviceImportRequest): Promise<StatusBlockchainBotIoaProductDeviceImportResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.statusBlockchainBotIoaProductDeviceImportEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: D02 按产品和MAC查询当前注册状态
   * Summary: D02 按产品和MAC查询当前注册状态
   */
  async statusBlockchainBotIoaProductDeviceImportEx(request: StatusBlockchainBotIoaProductDeviceImportRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<StatusBlockchainBotIoaProductDeviceImportResponse> {
    Util.validateModel(request);
    return $tea.cast<StatusBlockchainBotIoaProductDeviceImportResponse>(await this.doRequest("1.0", "blockchain.bot.ioa.product.device.import.status", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new StatusBlockchainBotIoaProductDeviceImportResponse({}));
  }

  /**
   * @remarks
   * Description: K10 按知识库分页查询文档列表（含解析状态）
   * Summary: K10 按知识库分页查询文档列表（含解析状态）
   */
  async listBlockchainBotIotsuccessProductKnowledgebaseContent(request: ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest): Promise<ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    let runtime = new $Util.RuntimeOptions({ });
    let headers : {[key: string ]: string} = { };
    return await this.listBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
  }

  /**
   * @remarks
   * Description: K10 按知识库分页查询文档列表（含解析状态）
   * Summary: K10 按知识库分页查询文档列表（含解析状态）
   */
  async listBlockchainBotIotsuccessProductKnowledgebaseContentEx(request: ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers: {[key: string ]: string}, runtime: $Util.RuntimeOptions): Promise<ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse> {
    Util.validateModel(request);
    return $tea.cast<ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse>(await this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.list", "HTTPS", "POST", `/gateway.do`, $tea.toMap(request), headers, runtime), new ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse({}));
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
