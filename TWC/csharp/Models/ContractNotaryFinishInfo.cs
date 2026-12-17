// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同存证结束信息
    public class ContractNotaryFinishInfo : TeaModel {
        // 本阶段存证内容哈希值
        /// <summary>
        /// <b>Example:</b>
        /// <para>content</para>
        /// </summary>
        [NameInMap("content")]
        [Validation(Required=true)]
        public string Content { get; set; }

        // 签署文件份数
        /// <summary>
        /// <b>Example:</b>
        /// <para>3</para>
        /// </summary>
        [NameInMap("file_num")]
        [Validation(Required=true)]
        public long? FileNum { get; set; }

        // 发起人ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>account_id_of_initiator</para>
        /// </summary>
        [NameInMap("initiator")]
        [Validation(Required=true)]
        public string Initiator { get; set; }

        // 签署人ID（支持多个，不同ID间用“,”分隔开）
        /// <summary>
        /// <b>Example:</b>
        /// <para>account_id_1,account_id_2</para>
        /// </summary>
        [NameInMap("signatories")]
        [Validation(Required=true)]
        public string Signatories { get; set; }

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

        // signatories对应的用户类型
        /// <summary>
        /// <b>Example:</b>
        /// <para>PERSON,ENTERPRISE,PERSON</para>
        /// </summary>
        [NameInMap("user_types")]
        [Validation(Required=false)]
        public string UserTypes { get; set; }

        // 签署合同所属行业
        /// <summary>
        /// <b>Example:</b>
        /// <para>finance</para>
        /// </summary>
        [NameInMap("business_type")]
        [Validation(Required=false)]
        public string BusinessType { get; set; }

        // 合同对应的金额，如果不涉及金额，填充为0，个数与file_num对应
        /// <summary>
        /// <b>Example:</b>
        /// <para>888,0,888</para>
        /// </summary>
        [NameInMap("amounts")]
        [Validation(Required=false)]
        public string Amounts { get; set; }

        // 签署方数量
        /// <summary>
        /// <b>Example:</b>
        /// <para>2</para>
        /// </summary>
        [NameInMap("sign_party_count")]
        [Validation(Required=false)]
        public long? SignPartyCount { get; set; }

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
        /// <para>a91a8201ad7362f9d224937cfb715b086ea1cf0d884f1c5b1f3ed092fddff1cqa</para>
        /// </summary>
        [NameInMap("detail_info_file_hash")]
        [Validation(Required=false)]
        public string DetailInfoFileHash { get; set; }

    }

}
