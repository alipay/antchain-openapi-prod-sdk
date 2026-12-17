// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 阶段存证进度查询结果
    public class PhaseQueryResult : TeaModel {
        // 阶段ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>4a605f04-ae9f-48d3-88ba-05c073ad5484</para>
        /// </summary>
        [NameInMap("phase_id")]
        [Validation(Required=true)]
        public string PhaseId { get; set; }

        // 阶段存证的链上交易Hash，只有status为FINISH才会返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a97900xx269</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 阶段存证状态
        /// <summary>
        /// <b>Example:</b>
        /// <para>FINISH</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 阶段注册成功时间戳
        /// <summary>
        /// <b>Example:</b>
        /// <para>12345678</para>
        /// </summary>
        [NameInMap("register_time")]
        [Validation(Required=true)]
        public long? RegisterTime { get; set; }

    }

}
