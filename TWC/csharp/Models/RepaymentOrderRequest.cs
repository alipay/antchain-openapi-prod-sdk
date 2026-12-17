// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 普通代扣规则
    public class RepaymentOrderRequest : TeaModel {
        // 代扣触发时间，精确到毫秒
        // java.lang.System#currentTimeMillis()
        /// <summary>
        /// <b>Example:</b>
        /// <para>12345600000</para>
        /// </summary>
        [NameInMap("pay_date")]
        [Validation(Required=true)]
        public long? PayDate { get; set; }

        // 代扣金额，整数 精确到分
        /// <summary>
        /// <b>Example:</b>
        /// <para>1000</para>
        /// </summary>
        [NameInMap("pay_money")]
        [Validation(Required=true)]
        public long? PayMoney { get; set; }

        // 是否用户签署成功后立即触发第一期代扣
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("trigger_immediately")]
        [Validation(Required=false)]
        public long? TriggerImmediately { get; set; }

    }

}
