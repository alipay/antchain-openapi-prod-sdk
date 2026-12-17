// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 文件签验签证书结构体
    public class ContractDocSignVerifyCertInfo : TeaModel {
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
        /// <para>536deb6bfce98a9143f143ca</para>
        /// </summary>
        [NameInMap("serial")]
        [Validation(Required=false)]
        public string Serial { get; set; }

        // 证书开始日期
        /// <summary>
        /// <b>Example:</b>
        /// <para>2020-04-13 11:46:18</para>
        /// </summary>
        [NameInMap("start_date")]
        [Validation(Required=false)]
        public string StartDate { get; set; }

        // 证书结束日期
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-04-13 11:46:18</para>
        /// </summary>
        [NameInMap("end_date")]
        [Validation(Required=false)]
        public string EndDate { get; set; }

        // 证书颁发机构
        /// <summary>
        /// <b>Example:</b>
        /// <para>智慧CA_测试</para>
        /// </summary>
        [NameInMap("issuer_cn")]
        [Validation(Required=false)]
        public string IssuerCn { get; set; }

    }

}
