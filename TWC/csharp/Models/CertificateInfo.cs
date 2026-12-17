// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 存证证明的证书信息
    public class CertificateInfo : TeaModel {
        // 存证证明的证书内容的SHA256哈希值
        /// <summary>
        /// <b>Example:</b>
        /// <para>6b7966f4a30a7fec43a6b5ca8e4610f63d320f03ee698945014c0bbc13c6beba</para>
        /// </summary>
        [NameInMap("hash")]
        [Validation(Required=true)]
        public string Hash { get; set; }

        // 存证证明的证书文件名
        /// <summary>
        /// <b>Example:</b>
        /// <para>resource_name.pdf</para>
        /// </summary>
        [NameInMap("resource_name")]
        [Validation(Required=true)]
        public string ResourceName { get; set; }

        // 存证证明的证书下载地址
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://resource_download_adderss">https://resource_download_adderss</a></para>
        /// </summary>
        [NameInMap("resource_url")]
        [Validation(Required=true)]
        public string ResourceUrl { get; set; }

    }

}
