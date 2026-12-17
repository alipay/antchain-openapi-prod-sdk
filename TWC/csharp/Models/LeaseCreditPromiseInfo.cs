// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 融资租赁资方承诺
    public class LeaseCreditPromiseInfo : TeaModel {
        // 租期index
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("term")]
        [Validation(Required=true)]
        public long? Term { get; set; }

        // 应还金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>123400</para>
        /// </summary>
        [NameInMap("pay_money")]
        [Validation(Required=true)]
        public long? PayMoney { get; set; }

        // 应还款时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2019-07-31 12:00:00</para>
        /// </summary>
        [NameInMap("pay_date")]
        [Validation(Required=true)]
        public string PayDate { get; set; }

        // 垫付日
        /// <summary>
        /// <b>Example:</b>
        /// <para>2019-07-31 12:00:00</para>
        /// </summary>
        [NameInMap("pay_in_advance_time")]
        [Validation(Required=true)]
        public string PayInAdvanceTime { get; set; }

        // 垫付金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>123400</para>
        /// </summary>
        [NameInMap("pay_in_advance_money")]
        [Validation(Required=true)]
        public long? PayInAdvanceMoney { get; set; }

    }

}
