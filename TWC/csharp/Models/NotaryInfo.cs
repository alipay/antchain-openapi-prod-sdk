// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 存证信息说明
    public class NotaryInfo : TeaModel {
        // 存证内容的哈希值，默认采用SHA256算法
        /// <summary>
        /// <b>Example:</b>
        /// <para>6b7966f4a30a7fec43a6b5ca8e4610f63d320f03ee698945014c0bbc13c6beba</para>
        /// </summary>
        [NameInMap("content_hash")]
        [Validation(Required=true)]
        public string ContentHash { get; set; }

        // 合作人（版权存证函专用），会展示在存证证明中
        /// <summary>
        /// <b>Example:</b>
        /// <para>合作人</para>
        /// </summary>
        [NameInMap("cooperation")]
        [Validation(Required=false)]
        public string Cooperation { get; set; }

        // 作品名称类型（版权存证函使用），会展示在存证证明中
        /// <summary>
        /// <b>Example:</b>
        /// <para>音乐/视频/小说等</para>
        /// </summary>
        [NameInMap("creation_type")]
        [Validation(Required=false)]
        public string CreationType { get; set; }

        // 如果是文件存证，可填写文件名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>name</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=false)]
        public string FileName { get; set; }

        // 计算content_hash的哈希算法，目前只支持SHA256
        /// <summary>
        /// <b>Example:</b>
        /// <para>SHA256</para>
        /// </summary>
        [NameInMap("hash_algorithm")]
        [Validation(Required=false)]
        public string HashAlgorithm { get; set; }

        // 申请平台名，用于在存证函上显示用名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>某某平台</para>
        /// </summary>
        [NameInMap("platform")]
        [Validation(Required=false)]
        public string Platform { get; set; }

        // 文件容量，默认为0
        /// <summary>
        /// <b>Example:</b>
        /// <para>1024</para>
        /// </summary>
        [NameInMap("size")]
        [Validation(Required=false)]
        public long? Size { get; set; }

        // 发起存证成功后，返回的存证凭据
        /// <summary>
        /// <b>Example:</b>
        /// <para>a89495ddd334870a58686afe48a8eb83efe2dd51e4c06da7220eb1cde0f995e2</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 存证事务ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>7bc888d8-1384-425c-9355-630cef0f4120</para>
        /// </summary>
        [NameInMap("transaction_id")]
        [Validation(Required=true)]
        public string TransactionId { get; set; }

    }

}
