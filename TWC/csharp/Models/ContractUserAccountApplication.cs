// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 个人信息
    public class ContractUserAccountApplication : TeaModel {
        // 邮箱地址，默认不变
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="mailto:xx@alipay.com">xx@alipay.com</a></para>
        /// </summary>
        [NameInMap("email")]
        [Validation(Required=false)]
        public string Email { get; set; }

        // 证件号，该字段只有为空才允许修改
        /// <summary>
        /// <b>Example:</b>
        /// <para>311111111111111111</para>
        /// </summary>
        [NameInMap("id_number")]
        [Validation(Required=false)]
        public string IdNumber { get; set; }

        // 证件类型，默认为身份证
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRED_PSN_CH_IDCARD</para>
        /// </summary>
        [NameInMap("id_type")]
        [Validation(Required=false)]
        public string IdType { get; set; }

        // 手机号码，默认不变
        /// <summary>
        /// <b>Example:</b>
        /// <para>15811111111</para>
        /// </summary>
        [NameInMap("mobile")]
        [Validation(Required=false)]
        public string Mobile { get; set; }

        // 姓名，默认不变
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 用户/经办人账号id
        /// <summary>
        /// <b>Example:</b>
        /// <para>ORGJC1CN1591674666666</para>
        /// </summary>
        [NameInMap("user_id")]
        [Validation(Required=true)]
        public string UserId { get; set; }

    }

}
