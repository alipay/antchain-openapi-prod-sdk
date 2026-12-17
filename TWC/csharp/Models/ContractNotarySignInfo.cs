// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同存证签署信息
    public class ContractNotarySignInfo : TeaModel {
        // 本阶段存证内容哈希值
        /// <summary>
        /// <b>Example:</b>
        /// <para>content</para>
        /// </summary>
        [NameInMap("content")]
        [Validation(Required=true)]
        public string Content { get; set; }

        // 电子合同文件hash，可能一次性签署多个文件，不同文件的hash间用“,”分隔开
        /// <summary>
        /// <b>Example:</b>
        /// <para>hash1,hash2</para>
        /// </summary>
        [NameInMap("contract_hash")]
        [Validation(Required=true)]
        public string ContractHash { get; set; }

        // 签署人ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>account_id_of_signatory</para>
        /// </summary>
        [NameInMap("signatory")]
        [Validation(Required=true)]
        public string Signatory { get; set; }

        // 存证阶段发生时间，UNIX时间戳(毫秒)
        /// <summary>
        /// <b>Example:</b>
        /// <para>1589198173000</para>
        /// </summary>
        [NameInMap("timestamp")]
        [Validation(Required=true)]
        public string Timestamp { get; set; }

        // 存证凭据，仅在批量核验时需要填写
        /// <summary>
        /// <b>Example:</b>
        /// <para>95a8201ad7362f9d224937cfb715b086ea1cf0d884f1c5b1f3ed092fddff1c92</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=false)]
        public string TxHash { get; set; }

        // 发起人名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("intiator_name")]
        [Validation(Required=false)]
        public string IntiatorName { get; set; }

        // 签署人名称,多个逗号隔开
        /// <summary>
        /// <b>Example:</b>
        /// <para>李四,王五</para>
        /// </summary>
        [NameInMap("signator_names")]
        [Validation(Required=false)]
        public string SignatorNames { get; set; }

        // 详细文件哈希
        /// <summary>
        /// <b>Example:</b>
        /// <para>91a8201ad7362f9d224937cfb715b086ea1cf0d884f1c5b1f3ed092fddff1cqa </para>
        /// </summary>
        [NameInMap("detail_info_file_hash")]
        [Validation(Required=false)]
        public string DetailInfoFileHash { get; set; }

    }

}
