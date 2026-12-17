// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 核验请求时对应的存证元数据
    public class NotaryCheckMeta : TeaModel {
        // 对应的法院编号
        /// <summary>
        /// <b>Example:</b>
        /// <para>hzfy</para>
        /// </summary>
        [NameInMap("agency_code")]
        [Validation(Required=false)]
        public string AgencyCode { get; set; }

        // 哈希算法, notary_type 为 HASH 时此参数必填
        /// <summary>
        /// <b>Example:</b>
        /// <para>SHA256</para>
        /// </summary>
        [NameInMap("hash_algorithm")]
        [Validation(Required=false)]
        public string HashAlgorithm { get; set; }

        // 存证内容
        /// <summary>
        /// <b>Example:</b>
        /// <para>5p2t5bee5LuK5aSp5aSp5rCU6Zi0</para>
        /// </summary>
        [NameInMap("notary_content")]
        [Validation(Required=true)]
        public string NotaryContent { get; set; }

        // 交易哈希
        /// <summary>
        /// <b>Example:</b>
        /// <para>aac0cf38b6072352f6b3be4cc0a3cf3950058472eacdda91e6723d75e2994567</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 应用ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>dstj</para>
        /// </summary>
        [NameInMap("application_code")]
        [Validation(Required=false)]
        public string ApplicationCode { get; set; }

    }

}
