// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 文本签证书信息
    public class ContractTextSignVerifyCertInfo : TeaModel {
        // 证书所有者
        /// <summary>
        /// <b>Example:</b>
        /// <para>杭州**有限公司</para>
        /// </summary>
        [NameInMap("owner")]
        [Validation(Required=false)]
        public string Owner { get; set; }

        // 证书序列号
        /// <summary>
        /// <b>Example:</b>
        /// <para>6bdea579b491bxxxxxxx</para>
        /// </summary>
        [NameInMap("serial")]
        [Validation(Required=false)]
        public string Serial { get; set; }

        // 证书有效期开始时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2020-04-13 11:46:18</para>
        /// </summary>
        [NameInMap("start_date")]
        [Validation(Required=false)]
        public string StartDate { get; set; }

        // 证书有效期结束时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-04-13 11:46:18</para>
        /// </summary>
        [NameInMap("end_date")]
        [Validation(Required=false)]
        public string EndDate { get; set; }

        // 证书发布者名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>智慧CA_测试CA</para>
        /// </summary>
        [NameInMap("issuer_cn")]
        [Validation(Required=false)]
        public string IssuerCn { get; set; }

    }

}
