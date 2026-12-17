// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 见证流程文档检验数据
    public class WitnessDocs : TeaModel {
        // 文档摘要值
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("doc_hash")]
        [Validation(Required=true)]
        public string DocHash { get; set; }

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
