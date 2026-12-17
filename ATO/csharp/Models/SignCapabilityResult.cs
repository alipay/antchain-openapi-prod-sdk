// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 能力进度
    public class SignCapabilityResult : TeaModel {
        // 能力：PREAUTH / WITHHOLD / CONTRACT
        /// <summary>
        /// <b>Example:</b>
        /// <para>PREAUTH</para>
        /// </summary>
        [NameInMap("capability")]
        [Validation(Required=false)]
        public string Capability { get; set; }

        // 能力状态,● NOT_NEEDED：方案不需要该能力（如仅预授权方案的代扣、未开启合同的方案）
        // ● NOT_STARTED：方案需要但尚未发起
        // ● PENDING：已发起，结果未知，等待回执或回查
        // ● SUCCESS：该能力签约成功
        // ● FAIL：业务拒签或失败，本签约单内不可重试
        // ● CANCELLED：已取消，不再参与判定
        /// <summary>
        /// <b>Example:</b>
        /// <para>NOT_NEEDED</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // status=FAIL 时的失败码，见后文说明
        /// <summary>
        /// <b>Example:</b>
        /// <para>错误码</para>
        /// </summary>
        [NameInMap("fail_code")]
        [Validation(Required=false)]
        public string FailCode { get; set; }

        // status=FAIL 时的失败描述
        /// <summary>
        /// <b>Example:</b>
        /// <para>失败信息</para>
        /// </summary>
        [NameInMap("fail_msg")]
        [Validation(Required=false)]
        public string FailMsg { get; set; }

    }

}
