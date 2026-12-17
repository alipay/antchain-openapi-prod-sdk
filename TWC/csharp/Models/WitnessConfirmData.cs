// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 见证流程文档确认数据
    public class WitnessConfirmData : TeaModel {
        // 文档fileKey
        /// <summary>
        /// <b>Example:</b>
        /// 
        /// </summary>
        [NameInMap("doc_file_key")]
        [Validation(Required=false)]
        public string DocFileKey { get; set; }

        // 文档摘要算法，SHA256
        /// <summary>
        /// <b>Example:</b>
        /// <para>SHA256</para>
        /// </summary>
        [NameInMap("hash_algorithm")]
        [Validation(Required=true)]
        public string HashAlgorithm { get; set; }

        // 签署后文档摘要值
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("signed_hash")]
        [Validation(Required=true)]
        public string SignedHash { get; set; }

        // 第三方文档id
        /// <summary>
        /// <b>Example:</b>
        /// <para>someId</para>
        /// </summary>
        [NameInMap("third_doc_id")]
        [Validation(Required=true)]
        public string ThirdDocId { get; set; }

    }

}
