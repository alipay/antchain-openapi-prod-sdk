// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 能力开关项
    public class SignCapabilityItem : TeaModel {
        // 能力编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>IDENTITY_MATCH</para>
        /// </summary>
        [NameInMap("capability_code")]
        [Validation(Required=true)]
        public string CapabilityCode { get; set; }

        // 是否开启
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("enabled")]
        [Validation(Required=true)]
        public bool? Enabled { get; set; }

    }

}
