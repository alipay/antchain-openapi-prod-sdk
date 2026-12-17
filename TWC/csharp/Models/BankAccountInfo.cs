// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 调解回款银行账户
    public class BankAccountInfo : TeaModel {
        // 开户名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>张某某</para>
        /// </summary>
        [NameInMap("account_name")]
        [Validation(Required=true)]
        public string AccountName { get; set; }

        // 开户行
        /// <summary>
        /// <b>Example:</b>
        /// <para>某某银行</para>
        /// </summary>
        [NameInMap("account_bank")]
        [Validation(Required=true)]
        public string AccountBank { get; set; }

        // 开户账号
        /// <summary>
        /// <b>Example:</b>
        /// <para>6234242342343456</para>
        /// </summary>
        [NameInMap("account_number")]
        [Validation(Required=true)]
        public string AccountNumber { get; set; }

        // 联系电话
        /// <summary>
        /// <b>Example:</b>
        /// <para>132312312xx</para>
        /// </summary>
        [NameInMap("account_phone")]
        [Validation(Required=true)]
        public string AccountPhone { get; set; }

    }

}
