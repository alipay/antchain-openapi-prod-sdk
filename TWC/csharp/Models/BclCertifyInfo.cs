// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 实人信息
    public class BclCertifyInfo : TeaModel {
        // 认证id
        /// <summary>
        /// <b>Example:</b>
        /// <para>071b2346e73dfe309345ff9954722d01</para>
        /// </summary>
        [NameInMap("certify_id")]
        [Validation(Required=false)]
        public string CertifyId { get; set; }

        // 认证url 如果status待认证,该字段非空,
        // 如果认证失败,这里的新的认证链接,支持重复认证
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://asdqweqw.com/asd">https://asdqweqw.com/asd</a></para>
        /// </summary>
        [NameInMap("certify_url")]
        [Validation(Required=false)]
        public string CertifyUrl { get; set; }

        // 认证描述
        /// <summary>
        /// <b>Example:</b>
        /// <para>通过</para>
        /// </summary>
        [NameInMap("result_desc")]
        [Validation(Required=false)]
        public string ResultDesc { get; set; }

        // 认证状态 
        // 1.待认证：INIT 
        // 2.认证成功：PASS 
        // 3.认证失败：FAIL
        /// <summary>
        /// <b>Example:</b>
        /// <para>INIT</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

    }

}
