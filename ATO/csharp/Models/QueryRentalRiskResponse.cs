// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QueryRentalRiskResponse : TeaModel {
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

        // 原始评分（0-100）
        [NameInMap("risk_score")]
        [Validation(Required=false)]
        public string RiskScore { get; set; }

        // 风控结果 PASS / REJECT
        [NameInMap("risk_result")]
        [Validation(Required=false)]
        public string RiskResult { get; set; }

        // 免押额度（分），按商家策略计算
        [NameInMap("free_deposit_amount")]
        [Validation(Required=false)]
        public long? FreeDepositAmount { get; set; }

        // 拒绝原因，REJECT 时返回
        [NameInMap("reject_reason")]
        [Validation(Required=false)]
        public string RejectReason { get; set; }

        // 风控区间
        [NameInMap("risk_rank")]
        [Validation(Required=false)]
        public long? RiskRank { get; set; }

    }

}
