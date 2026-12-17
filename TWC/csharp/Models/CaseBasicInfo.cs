// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 自动进件案件基础信息
    public class CaseBasicInfo : TeaModel {
        // 案件租户id
        /// <summary>
        /// <b>Example:</b>
        /// <para>ORGJC1CN</para>
        /// </summary>
        [NameInMap("biz_tenant_id")]
        [Validation(Required=true)]
        public string BizTenantId { get; set; }

        // 案件类型:LEASE：租赁，FINANCIAL：金融，OTHER：其他
        /// <summary>
        /// <b>Example:</b>
        /// <para>LEASE</para>
        /// </summary>
        [NameInMap("case_type")]
        [Validation(Required=true)]
        public string CaseType { get; set; }

        // 标的金额（单位元）
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("amount")]
        [Validation(Required=false)]
        public string Amount { get; set; }

        // 业务来源主键
        /// <summary>
        /// <b>Example:</b>
        /// <para>232278957595482</para>
        /// </summary>
        [NameInMap("input_source_id")]
        [Validation(Required=true)]
        public string InputSourceId { get; set; }

        // 案件进件来源 
        /// <summary>
        /// <b>Example:</b>
        /// <para>租赁宝</para>
        /// </summary>
        [NameInMap("input_source")]
        [Validation(Required=true)]
        public string InputSource { get; set; }

        // 根据业务来源主键对应订单号下的租赁事实报告和证据列表页面的嵌入URL
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://www.aliyun.com">https://www.aliyun.com</a></para>
        /// </summary>
        [NameInMap("case_ext")]
        [Validation(Required=false)]
        public string CaseExt { get; set; }

    }

}
