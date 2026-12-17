// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 平台方经办人信息
    public class ContractPlatformAccountApplication : TeaModel {
        // 邮箱地址
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="mailto:xx@alipay.com">xx@alipay.com</a></para>
        /// </summary>
        [NameInMap("email")]
        [Validation(Required=false)]
        public string Email { get; set; }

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
        /// <para>CRED_PSN_CH_IDCARD</para>
        /// </summary>
        [NameInMap("id_type")]
        [Validation(Required=true)]
        public string IdType { get; set; }

        // 手机号码
        /// <summary>
        /// <b>Example:</b>
        /// <para>15811111111</para>
        /// </summary>
        [NameInMap("mobile")]
        [Validation(Required=false)]
        public string Mobile { get; set; }

        // 姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 用户唯一标识，可传入第三方平台的个人用户id等
        /// <summary>
        /// <b>Example:</b>
        /// <para>A001</para>
        /// </summary>
        [NameInMap("user_id")]
        [Validation(Required=true)]
        public string UserId { get; set; }

    }

}
