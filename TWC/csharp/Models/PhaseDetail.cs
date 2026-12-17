// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 阶段详情信息
    public class PhaseDetail : TeaModel {
        // 阶段id
        /// <summary>
        /// <b>Example:</b>
        /// <para>877c4383-9c83-477b-b7ec-03828a946***</para>
        /// </summary>
        [NameInMap("phase_id")]
        [Validation(Required=true)]
        public string PhaseId { get; set; }

        // 阶段编号
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("phase_no")]
        [Validation(Required=true)]
        public long? PhaseNo { get; set; }

        // 阶段存证时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1661262742335</para>
        /// </summary>
        [NameInMap("register_time")]
        [Validation(Required=true)]
        public long? RegisterTime { get; set; }

        // 阶段存证凭据
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 模板字段类型，Hash/Structure，(Hash->哈希,Structure->结构化)
        /// <summary>
        /// <b>Example:</b>
        /// <para>Hash/Structure</para>
        /// </summary>
        [NameInMap("data_type")]
        [Validation(Required=true)]
        public string DataType { get; set; }

        // 阶段存证内容
        // 如果模板数据类型定义是Hash(哈希)则返回存证时Hash
        // 如果定义是Structure(结构化)，则返回所有字段json对象的字符串Base64后的值
        /// <summary>
        /// <b>Example:</b>
        /// <para>111111</para>
        /// </summary>
        [NameInMap("notary_content")]
        [Validation(Required=true)]
        public string NotaryContent { get; set; }

        // 模板字段类型为Structure时才有值，结构化数据里面英文key对应的中文名称关系，json格式，key为字段英文名，value为字段中文名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>{ &quot;name&quot;:&quot;名称&quot; }</para>
        /// </summary>
        [NameInMap("data_type_key")]
        [Validation(Required=true)]
        public string DataTypeKey { get; set; }

    }

}
