// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 租赁业务存证信息记录
    public class LeaseNotaryRecord : TeaModel {
        // 存证阶段
        /// <summary>
        /// <b>Example:</b>
        /// <para>PLACE_ORDER</para>
        /// </summary>
        [NameInMap("phase")]
        [Validation(Required=true)]
        public string Phase { get; set; }

        // 交易哈希，存证记录唯一标识
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

    }

}
