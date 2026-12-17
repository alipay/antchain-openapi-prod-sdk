// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QuerySignSchemeResponse : TeaModel {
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

        // 签约单状态
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 签约场景： RENTAL（短租）
        [NameInMap("scene")]
        [Validation(Required=false)]
        public string Scene { get; set; }

        // 预授权冻结进度；方案不含预授权返回 status=NOT_NEEDED
        [NameInMap("preauth_result")]
        [Validation(Required=false)]
        public SignCapabilityResult PreauthResult { get; set; }

        // 代扣签约进度；方案不含代扣返回 status=NOT\_NEEDED。组合方案的代扣与预授权一并发起，二者各自独立收敛
        [NameInMap("withhold_result")]
        [Validation(Required=false)]
        public SignCapabilityResult WithholdResult { get; set; }

        // 合同签署进度；方案不含合同返回 status=NOT\_NEEDED
        [NameInMap("contract_result")]
        [Validation(Required=false)]
        public SignCapabilityResult ContractResult { get; set; }

        // 代扣协议号；方案不含代扣时为空
        [NameInMap("agreement_no")]
        [Validation(Required=false)]
        public string AgreementNo { get; set; }

        // 合同签署单号；方案不含合同时为空
        [NameInMap("contract_sign_no")]
        [Validation(Required=false)]
        public string ContractSignNo { get; set; }

        // 押金方案
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 商品押金（分）
        [NameInMap("deposit_amount")]
        [Validation(Required=false)]
        public long? DepositAmount { get; set; }

        // 信用减免金额（分）
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 预授权申请冻结额（分），建单/改方案落库的申请额，不参与成功判定
        [NameInMap("preauth_amount")]
        [Validation(Required=false)]
        public long? PreauthAmount { get; set; }

        // 预授权实际冻结额（分），签约完成判定的资金依据；方案不含预授权或尚未冻结时为空
        [NameInMap("preauth_frozen_amount")]
        [Validation(Required=false)]
        public long? PreauthFrozenAmount { get; set; }

        // 签约后超期时长（分钟），建单/改方案落库值，签约完成时随订单域 signed 透传
        [NameInMap("signed_overdue_minutes")]
        [Validation(Required=false)]
        public long? SignedOverdueMinutes { get; set; }

        // 仍有效、已保存的拉起参数列表，结构与发起签约返回的 actions 相同；无可用拉起参数时为空列表
        [NameInMap("actions")]
        [Validation(Required=false)]
        public List<SignActionInfo> Actions { get; set; }

    }

}
