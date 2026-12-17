// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 能力命中原因
    public class SignCapabilityReason : TeaModel {
        // 能力编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>IDENTITY_MATCH</para>
        /// </summary>
        [NameInMap("capability_code")]
        [Validation(Required=true)]
        public string CapabilityCode { get; set; }

        // 命中原因，仅排查用
        /// <summary>
        /// <b>Example:</b>
        /// <para>TENANT_WHITELIST</para>
        /// </summary>
        [NameInMap("reason")]
        [Validation(Required=false)]
        public string Reason { get; set; }

    }

}
