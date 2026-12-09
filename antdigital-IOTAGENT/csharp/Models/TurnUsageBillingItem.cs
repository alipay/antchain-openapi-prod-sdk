// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 按计费口径分组的小计；仅存在不同计费口径时返回
    public class TurnUsageBillingItem : TeaModel {
        // 计费项标识
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("billing_item_id")]
        [Validation(Required=true)]
        public string BillingItemId { get; set; }

        // 模型名
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("model")]
        [Validation(Required=false)]
        public string Model { get; set; }

        // 该组汇总
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("total_usage")]
        [Validation(Required=true)]
        public TurnUsageTotal TotalUsage { get; set; }

    }

}
