// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.GESAAS_SPI.Models
{
    // 订单同步结果
    public class OrderSyncResult : TeaModel {
        // 订单总数
        /// <summary>
        /// <b>Example:</b>
        /// <para>20</para>
        /// </summary>
        [NameInMap("total_count")]
        [Validation(Required=true)]
        public long? TotalCount { get; set; }

        // 成功数量
        /// <summary>
        /// <b>Example:</b>
        /// <para>12</para>
        /// </summary>
        [NameInMap("success_count")]
        [Validation(Required=true)]
        public long? SuccessCount { get; set; }

        // 失败数量
        /// <summary>
        /// <b>Example:</b>
        /// <para>8</para>
        /// </summary>
        [NameInMap("fail_count")]
        [Validation(Required=false)]
        public long? FailCount { get; set; }

        // 失败订单列表
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("fail_list")]
        [Validation(Required=false)]
        public List<FailOrderDetail> FailList { get; set; }

    }

}
