// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 文件信息
    public class BclFileInfo : TeaModel {
        // 文件名称 包含后缀
        /// <summary>
        /// <b>Example:</b>
        /// <para>asasd物流.jpg</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

        // 文件下载链接
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://oss.com/asdqwe">https://oss.com/asdqwe</a></para>
        /// </summary>
        [NameInMap("file_url")]
        [Validation(Required=true)]
        public string FileUrl { get; set; }

    }

}
