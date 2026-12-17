// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同文档的下载地址
    public class ContractDocAddress : TeaModel {
        // 电子合同文档ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>01e50a9cedb74493a2d320b4f4732a29</para>
        /// </summary>
        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 电子合同文档名称，默认文件名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>第一份合同.pdf</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

        // 电子合同下载文档地址, 有效时间1小时
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://xxxoss.oss-cn-hangzhou.aliyuncs.com/xxx.pdf?Expires=xxx&OSSAccessKeyId=xxx&Signature=xxx">https://xxxoss.oss-cn-hangzhou.aliyuncs.com/xxx.pdf?Expires=xxx&amp;OSSAccessKeyId=xxx&amp;Signature=xxx</a></para>
        /// </summary>
        [NameInMap("file_url")]
        [Validation(Required=true)]
        public string FileUrl { get; set; }

        // 合同文件的存证地址
        /// <summary>
        /// <b>Example:</b>
        /// <para>a89495ddd334870a58686afe48a8eb83efe2dd51e4c06da7220eb1cde0f995e2</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=false)]
        public string TxHash { get; set; }

    }

}
