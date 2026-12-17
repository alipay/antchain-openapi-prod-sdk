// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 签约进度
    public class RentalSignStatusResp : TeaModel {
        // 订单号
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026111200012345</para>
        /// </summary>
        [NameInMap("order_id")]
        [Validation(Required=false)]
        public string OrderId { get; set; }

        // 签约单号
        /// <summary>
        /// <b>Example:</b>
        /// <para>RS20261112000123</para>
        /// </summary>
        [NameInMap("sign_no")]
        [Validation(Required=false)]
        public string SignNo { get; set; }

        // 签约单状态
        /// <summary>
        /// <b>Example:</b>
        /// <para>SIGNING</para>
        /// </summary>
        [NameInMap("sign_status")]
        [Validation(Required=false)]
        public string SignStatus { get; set; }

        // 押金方案
        /// <summary>
        /// <b>Example:</b>
        /// <para>FREE_WITH_PREAUTH</para>
        /// </summary>
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 商品押金（分）
        /// <summary>
        /// <b>Example:</b>
        /// <para>50000</para>
        /// </summary>
        [NameInMap("deposit_amount")]
        [Validation(Required=false)]
        public long? DepositAmount { get; set; }

        // 信用减免金额（分）
        /// <summary>
        /// <b>Example:</b>
        /// <para>20000</para>
        /// </summary>
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 预授权冻结进度；方案不含预授权返回 status=NOT\_NEEDED
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("preauth_result")]
        [Validation(Required=false)]
        public SignCapabilityResult PreauthResult { get; set; }

        // 代扣签约进度；方案不含代扣返回 status=NOT\_NEEDED。组合方案的代扣与预授权一并发起，二者各自独立收敛
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("withhold_result")]
        [Validation(Required=false)]
        public SignCapabilityResult WithholdResult { get; set; }

        // 合同签署进度；方案不含合同返回 status=NOT\_NEEDED
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("contract_result")]
        [Validation(Required=false)]
        public SignCapabilityResult ContractResult { get; set; }

        // 当前仍有效、可拉起的参数列表，结构与发起签约返回的 actions 相同；无可用拉起参数时为空列表
        /// <summary>
        /// <b>Example:</b>
        /// <para>[{}]</para>
        /// </summary>
        [NameInMap("action_available_list")]
        [Validation(Required=false)]
        public List<SignActionInfo> ActionAvailableList { get; set; }

        // 签约尚未完成的原因说明，由当前子结果与实时回查结果实时生成，不持久化；signStatus=SUCCESS 时为空
        /// <summary>
        /// <b>Example:</b>
        /// <para>原因说明</para>
        /// </summary>
        [NameInMap("unmet_reason")]
        [Validation(Required=false)]
        public string UnmetReason { get; set; }

    }

}
