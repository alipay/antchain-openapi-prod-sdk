// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 更新后平台方企业信息
    public class ContractPlatformApplication : TeaModel {
        // 证件号
        /// <summary>
        /// <b>Example:</b>
        /// <para>311111111111111111</para>
        /// </summary>
        [NameInMap("id_number")]
        [Validation(Required=true)]
        public string IdNumber { get; set; }

        // 证件类型
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRED_ORG_USCC</para>
        /// </summary>
        [NameInMap("id_type")]
        [Validation(Required=true)]
        public string IdType { get; set; }

        // 企业法人名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("org_legal_name")]
        [Validation(Required=false)]
        public string OrgLegalName { get; set; }

        // 企业法人证件号
        /// <summary>
        /// <b>Example:</b>
        /// <para>311111111111111111</para>
        /// </summary>
        [NameInMap("org_legal_id_number")]
        [Validation(Required=false)]
        public string OrgLegalIdNumber { get; set; }

        // 机构名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>测试企业</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 平台方账号id
        /// <summary>
        /// <b>Example:</b>
        /// <para>5c66842caf754a6dada4124b66666666</para>
        /// </summary>
        [NameInMap("platform_id")]
        [Validation(Required=true)]
        public string PlatformId { get; set; }

    }

}
