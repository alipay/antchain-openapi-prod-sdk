// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 租赁风控查询的实体描述
    public class LesseePerson : TeaModel {
        // 承租人姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>王一</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 承租人身份证号
        /// <summary>
        /// <b>Example:</b>
        /// <para>11000000XXX</para>
        /// </summary>
        [NameInMap("cert_no")]
        [Validation(Required=true)]
        public string CertNo { get; set; }

        // 承租人手机号
        /// <summary>
        /// <b>Example:</b>
        /// <para>130XXXX0123</para>
        /// </summary>
        [NameInMap("mobile")]
        [Validation(Required=true)]
        public string Mobile { get; set; }

    }

}
