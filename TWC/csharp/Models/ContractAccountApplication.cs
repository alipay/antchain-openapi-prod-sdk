// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 智能合同个人账户创建申请信息
    public class ContractAccountApplication : TeaModel {
        // 邮箱地址，默认空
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

        // 目前仅支持CRED_PSN_CH_IDCARD，即身份证号码
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRED_PSN_CH_IDCARD</para>
        /// </summary>
        [NameInMap("id_type")]
        [Validation(Required=true)]
        public string IdType { get; set; }

        // 手机号码，默认空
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

        // 是否灰度切流: true-灰度切流。false-灰度切流
        /// <summary>
        /// <b>Example:</b>
        /// <para>false</para>
        /// </summary>
        [NameInMap("new_app_id")]
        [Validation(Required=false)]
        public bool? NewAppId { get; set; }

    }

}
