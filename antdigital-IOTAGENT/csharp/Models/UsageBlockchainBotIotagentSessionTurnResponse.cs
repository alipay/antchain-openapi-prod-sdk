// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class UsageBlockchainBotIotagentSessionTurnResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 会话ID
        [NameInMap("session_id")]
        [Validation(Required=false)]
        public string SessionId { get; set; }

        // 轮次ID
        [NameInMap("turn_id")]
        [Validation(Required=false)]
        public string TurnId { get; set; }

        // 结算状态：PENDING（运行中/等待输入/待核实，退避补查）或 FINAL
        [NameInMap("settlement_status")]
        [Validation(Required=false)]
        public string SettlementStatus { get; set; }

        // 结算凭证号，仅 FINAL 有值；与 Chat 收流帧一致，按此幂等落账
        [NameInMap("usage_id")]
        [Validation(Required=false)]
        public string UsageId { get; set; }

        // 结算计量是否完整（不表示业务成功），仅 FINAL 有值
        [NameInMap("complete")]
        [Validation(Required=false)]
        public bool? Complete { get; set; }

        // Turn 开始至业务终态的墙钟耗时（毫秒），仅 FINAL 有值
        [NameInMap("turn_duration_ms")]
        [Validation(Required=false)]
        public long? TurnDurationMs { get; set; }

        // 整轮汇总，仅 FINAL 有值
        [NameInMap("total_usage")]
        [Validation(Required=false)]
        public TurnUsageTotal TotalUsage { get; set; }

        // 逐次模型调用明细，仅 FINAL 有值
        [NameInMap("model_calls")]
        [Validation(Required=false)]
        public List<TurnUsageModelCall> ModelCalls { get; set; }

        // 按计费口径分组小计，仅存在不同计费口径时返回
        [NameInMap("usage_by_billing_item")]
        [Validation(Required=false)]
        public List<TurnUsageBillingItem> UsageByBillingItem { get; set; }

    }

}
