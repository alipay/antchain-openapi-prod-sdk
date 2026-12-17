// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 更新后平台方经办人信息
    public class ContractCreatorApplication : TeaModel {
        // 邮箱地址
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="mailto:wutest@tsign.com">wutest@tsign.com</a></para>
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

        // 创建人ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>0178c086a740475caf516f37901352b3</para>
        /// </summary>
        [NameInMap("creator_id")]
        [Validation(Required=true)]
        public string CreatorId { get; set; }

    }

}
