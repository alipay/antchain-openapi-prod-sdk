// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 签署子任务完成的文件里表
    public class AntSignFileResult : TeaModel {
        // fileName	文件名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>111.pdf</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=false)]
        public string FileName { get; set; }

        // 文件osskey
        /// <summary>
        /// <b>Example:</b>
        /// <para>key</para>
        /// </summary>
        [NameInMap("file_key")]
        [Validation(Required=false)]
        public string FileKey { get; set; }

        // 文件id
        /// <summary>
        /// <b>Example:</b>
        /// <para>12313124112</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=false)]
        public string FileId { get; set; }

        // 文件http链接
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="http://aaaa">http://aaaa</a></para>
        /// </summary>
        [NameInMap("http_file_url")]
        [Validation(Required=false)]
        public string HttpFileUrl { get; set; }

    }

}
