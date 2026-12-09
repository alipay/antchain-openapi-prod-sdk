// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.SKINTELLIDOCTOR.Models
{
    // 拒绝明细
    public class RejectDetail : TeaModel {
        // 在 dataList 中的位置(0-based)
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("index")]
        [Validation(Required=true)]
        public long? Index { get; set; }

        // 被拒绝数据的 dataId
        /// <summary>
        /// <b>Example:</b>
        /// <para>xxx</para>
        /// </summary>
        [NameInMap("dataid")]
        [Validation(Required=true)]
        public string Dataid { get; set; }

        // 拒绝原因
        /// <summary>
        /// <b>Example:</b>
        /// <para>xxxx</para>
        /// </summary>
        [NameInMap("reason")]
        [Validation(Required=true)]
        public string Reason { get; set; }

    }

}
