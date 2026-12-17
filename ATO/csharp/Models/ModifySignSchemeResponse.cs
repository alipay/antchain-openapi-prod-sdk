// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ModifySignSchemeResponse : TeaModel {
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

        // 押金方案
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 经校验落库的信用减免金额（分）
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 动作集：是否需要预授权冻结
        [NameInMap("need_preauth")]
        [Validation(Required=false)]
        public bool? NeedPreauth { get; set; }

        // 动作集：是否需要代扣签约（含信用减免的方案为 true；组合方案的代扣与预授权一并发起）
        [NameInMap("need_withhold")]
        [Validation(Required=false)]
        public bool? NeedWithhold { get; set; }

        // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
        [NameInMap("need_contract")]
        [Validation(Required=false)]
        public bool? NeedContract { get; set; }

        // 协议清单，随免押/预授权参与与否变化
        [NameInMap("agreement_list")]
        [Validation(Required=false)]
        public List<string> AgreementList { get; set; }

    }

}
