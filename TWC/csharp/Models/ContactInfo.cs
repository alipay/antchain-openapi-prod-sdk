// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 调解沟通联系人
    public class ContactInfo : TeaModel {
        // 联系人-姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("contact_name")]
        [Validation(Required=true)]
        public string ContactName { get; set; }

        // 联系人-电话
        /// <summary>
        /// <b>Example:</b>
        /// <para>18888xxxx66</para>
        /// </summary>
        [NameInMap("contact_phone")]
        [Validation(Required=true)]
        public string ContactPhone { get; set; }

        // 联系人-电子邮箱
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="mailto:aaaaa@qq.com">aaaaa@qq.com</a></para>
        /// </summary>
        [NameInMap("contact_email")]
        [Validation(Required=true)]
        public string ContactEmail { get; set; }

    }

}
