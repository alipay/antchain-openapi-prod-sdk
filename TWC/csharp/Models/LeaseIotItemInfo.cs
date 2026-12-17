// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 融资租赁中IOT设备详情
    public class LeaseIotItemInfo : TeaModel {
        // 证据的时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2018-10-10T10:10:00Z</para>
        /// </summary>
        [NameInMap("date")]
        [Validation(Required=true, Pattern="\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")]
        public string Date { get; set; }

        // 证据的txHash
        /// <summary>
        /// <b>Example:</b>
        /// <para>0xaaaaabbbbbcccc</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 证据的原始数据，默认为空或加密状态，除非调用方为授权用户（如出资方等
        /// <summary>
        /// <b>Example:</b>
        /// <para>&quot;&quot;</para>
        /// </summary>
        [NameInMap("raw_data")]
        [Validation(Required=true)]
        public string RawData { get; set; }

    }

}
