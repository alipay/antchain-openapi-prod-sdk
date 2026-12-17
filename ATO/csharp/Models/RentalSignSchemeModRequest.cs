// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 押金方案修改请求
    public class RentalSignSchemeModRequest : TeaModel {
        // 押金方案
        /// <summary>
        /// <b>Example:</b>
        /// <para>PREAUTH_ONLY</para>
        /// </summary>
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 信用减免金额（分）。仅免押=depositAmount，仅预授权=0，免押&预授权 ∈ (0, depositAmount)
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 预授权申请冻结额（分）。仅预授权=depositAmount；免押&预授权满足 0 < preauthAmount ≤ depositAmount；仅免押=0
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("preauth_amount")]
        [Validation(Required=false)]
        public long? PreauthAmount { get; set; }

        // 代扣协议额度（分），所有含信用减免的方案必须等于 creditReduceAmount；仅预授权=0
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("withhold_quota")]
        [Validation(Required=false)]
        public long? WithholdQuota { get; set; }

        // 签约后允许的超期时长（分钟），必填，大于 0，最大 4320；签约完成时随订单域 signed 透传，用于订单侧计算关单时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1440</para>
        /// </summary>
        [NameInMap("signed_overdue_minutes")]
        [Validation(Required=false)]
        public long? SignedOverdueMinutes { get; set; }

    }

}
