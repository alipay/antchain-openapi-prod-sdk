// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同存证合同文档信息
    public class ContractNotaryDocumentInfo : TeaModel {
        // 签署完成的合同hash
        /// <summary>
        /// <b>Example:</b>
        /// <para>content</para>
        /// </summary>
        [NameInMap("content")]
        [Validation(Required=true)]
        public string Content { get; set; }

        // 签署人ID（支持多个，不同ID间用“,”分隔开）
        /// <summary>
        /// <b>Example:</b>
        /// <para>account_id_1,account_id_2</para>
        /// </summary>
        [NameInMap("signatories")]
        [Validation(Required=true)]
        public string Signatories { get; set; }

        // 存证结束时间，UNIX时间戳(毫秒)
        /// <summary>
        /// <b>Example:</b>
        /// <para>1589198173000</para>
        /// </summary>
        [NameInMap("timestamp")]
        [Validation(Required=true)]
        public string Timestamp { get; set; }

        // 存证凭据，仅在批量核验时需要填写
        /// <summary>
        /// <b>Example:</b>
        /// <para>95a8201ad7362f9d224937cfb715b086ea1cf0d884f1c5b1f3ed092fddff1c92</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=false)]
        public string TxHash { get; set; }

        // 签署的文件ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

    }

}
