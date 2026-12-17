// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 签约受理结果
    public class RentalSignInitiateResp : TeaModel {
        // 受理后的签约单状态,首次受理为 SIGNING
        /// <summary>
        /// <b>Example:</b>
        /// <para>SIGNING</para>
        /// </summary>
        [NameInMap("sign_status")]
        [Validation(Required=false)]
        public string SignStatus { get; set; }

        // 本次受理返回的拉起参数列表，一个能力一条；空列表表示本次受理没有可返回的拉起参数（如重复受理）
        /// <summary>
        /// <b>Example:</b>
        /// <para>[{&quot;capability&quot;:&quot;PREAUTH&quot;,&quot;actionUrl&quot;:&quot;orderStr=2026111200012345PREAUTH&quot;,&quot;initiateResult&quot;:&quot;PENDING&quot;},{&quot;capability&quot;:&quot;WITHHOLD&quot;,&quot;actionUrl&quot;:&quot;signStr=2026111200012345WITHHOLD&quot;,&quot;initiateResult&quot;:&quot;PENDING&quot;}]</para>
        /// </summary>
        [NameInMap("actions")]
        [Validation(Required=false)]
        public List<SignActionInfo> Actions { get; set; }

    }

}
