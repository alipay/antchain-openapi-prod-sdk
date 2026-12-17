// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 法务电子签章图片信息
    public class PngDetails : TeaModel {
        // 明细唯一id
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("id")]
        [Validation(Required=true)]
        public string Id { get; set; }

        // 图片 osskey
        /// <summary>
        /// <b>Example:</b>
        /// <para>ESIGN/ato/ca_png/ORG/111.png</para>
        /// </summary>
        [NameInMap("file_key")]
        [Validation(Required=true)]
        public string FileKey { get; set; }

    }

}
