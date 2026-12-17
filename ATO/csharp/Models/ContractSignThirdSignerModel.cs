// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 第三方签署人
    public class ContractSignThirdSignerModel : TeaModel {
        // 三方机构签章位标签
        /// <summary>
        /// <b>Example:</b>
        /// <para>bingfang</para>
        /// </summary>
        [NameInMap("tag")]
        [Validation(Required=true)]
        public string Tag { get; set; }

        // 落章顺序
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("sign_order")]
        [Validation(Required=false)]
        public long? SignOrder { get; set; }

        // 三方机构名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>测试三方企业</para>
        /// </summary>
        [NameInMap("org_name")]
        [Validation(Required=true)]
        public string OrgName { get; set; }

        // 机构证件类型
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRED_ORG_USCC</para>
        /// </summary>
        [NameInMap("org_id_type")]
        [Validation(Required=true)]
        public string OrgIdType { get; set; }

        // 三方机构证件号
        /// <summary>
        /// <b>Example:</b>
        /// <para>91301010101010101A</para>
        /// </summary>
        [NameInMap("org_id_number")]
        [Validation(Required=true)]
        public string OrgIdNumber { get; set; }

        // 三方机构法人姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>李先生</para>
        /// </summary>
        [NameInMap("org_legal_name")]
        [Validation(Required=false)]
        public string OrgLegalName { get; set; }

        // 三方机构法人证件号
        /// <summary>
        /// <b>Example:</b>
        /// <para>91301010101010101A</para>
        /// </summary>
        [NameInMap("org_legal_id_number")]
        [Validation(Required=false)]
        public string OrgLegalIdNumber { get; set; }

        // 三方机构印章 ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>21214212134123413413</para>
        /// </summary>
        [NameInMap("seal_id")]
        [Validation(Required=false)]
        public string SealId { get; set; }

    }

}
