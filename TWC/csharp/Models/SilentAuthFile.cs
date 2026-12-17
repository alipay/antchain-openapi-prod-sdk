// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 线下实名认证授权材料
    public class SilentAuthFile : TeaModel {
        // 所属账号id，即个人账号id或机构账号id。如不传，则默认属于对接平台
        /// <summary>
        /// <b>Example:</b>
        /// <para>1780544516612</para>
        /// </summary>
        [NameInMap("account_id")]
        [Validation(Required=true)]
        public string AccountId { get; set; }

        // 先计算文件md5值，在对该md5值进行base64编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>eGMHwA4TWnbg6PYKMxreUQ==</para>
        /// </summary>
        [NameInMap("content_md5")]
        [Validation(Required=true)]
        public string ContentMd5 { get; set; }

        // 目标文件的MIME类型
        /// <summary>
        /// <b>Example:</b>
        /// <para>application/octet-stream</para>
        /// </summary>
        [NameInMap("content_type")]
        [Validation(Required=true)]
        public string ContentType { get; set; }

        // 是否需要转成pdf，如果模板文件为.doc/.docx 传true，为pdf传false
        /// <summary>
        /// <b>Example:</b>
        /// <para>false</para>
        /// </summary>
        [NameInMap("convert_2_pdf")]
        [Validation(Required=true)]
        public bool? Convert2Pdf { get; set; }

        // 文件大小，单位byte
        /// <summary>
        /// <b>Example:</b>
        /// <para>2542635</para>
        /// </summary>
        [NameInMap("file_size")]
        [Validation(Required=true)]
        public long? FileSize { get; set; }

        // 文件名称（必须带上文件扩展名，不然会导致后续发起流程校验过不去 示例：合同.pdf ）
        /// <summary>
        /// <b>Example:</b>
        /// <para>附件.pdf</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

    }

}
