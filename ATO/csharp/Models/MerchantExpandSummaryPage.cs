// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 商户进件记录分页对象
    public class MerchantExpandSummaryPage : TeaModel {
        // 进件id
        /// <summary>
        /// <b>Example:</b>
        /// <para>1231234343423423</para>
        /// </summary>
        [NameInMap("pay_expand_id")]
        [Validation(Required=true)]
        public string PayExpandId { get; set; }

        // 支付渠道
        // JDPAY
        // ALIPAY
        /// <summary>
        /// <b>Example:</b>
        /// <para>JDPAY</para>
        /// </summary>
        [NameInMap("pay_channel")]
        [Validation(Required=true)]
        public string PayChannel { get; set; }

        // 进件审核状态
        /// <summary>
        /// <b>Example:</b>
        /// <para>SUCCESS</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 创建时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2025-12-22 10:00:00</para>
        /// </summary>
        [NameInMap("create_time")]
        [Validation(Required=true)]
        public string CreateTime { get; set; }

        // 最后修改时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2025-12-25 10:00:00</para>
        /// </summary>
        [NameInMap("update_time")]
        [Validation(Required=true)]
        public string UpdateTime { get; set; }

        // 商户进件开通服务
        /// <summary>
        /// <b>Example:</b>
        /// <para>[&quot;聚合支付&quot;]</para>
        /// </summary>
        [NameInMap("open_service_list")]
        [Validation(Required=false)]
        public string OpenServiceList { get; set; }

    }

}
