// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 合同存证信息
    public class ContractNotaryInfo : TeaModel {
        // 存证地址
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 存证相关联的文档ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("doc_id")]
        [Validation(Required=false)]
        public string DocId { get; set; }

        // 存证的内容哈希值
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("content_hash")]
        [Validation(Required=false)]
        public string ContentHash { get; set; }

        // 存证事务ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>61d0147c-5e6d-46e8-8030-5c2fedb6cbc9</para>
        /// </summary>
        [NameInMap("transaction_id")]
        [Validation(Required=true)]
        public string TransactionId { get; set; }

    }

}
