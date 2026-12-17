// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 拉起参数
    public class SignActionInfo : TeaModel {
        // 能力：WITHHOLD 代扣签约 / PREAUTH 预授权冻结 / CONTRACT 合同签署
        /// <summary>
        /// <b>Example:</b>
        /// <para>WITHHOLD</para>
        /// </summary>
        [NameInMap("capability")]
        [Validation(Required=false)]
        public string Capability { get; set; }

        // 拉起参数：代扣为支付宝签约串、预授权为 orderStr、合同为签署链接。须原样传给淘宝小程序唤起对应页面；仅代表可拉起，不代表签约成功
        /// <summary>
        /// <b>Example:</b>
        /// <para>orderStr</para>
        /// </summary>
        [NameInMap("action_url")]
        [Validation(Required=false)]
        public string ActionUrl { get; set; }

        // PENDING 已受理且已返回拉起参数；FAIL 项不再重复返回拉起参数，须重新下单
        /// <summary>
        /// <b>Example:</b>
        /// <para>PENDING</para>
        /// </summary>
        [NameInMap("initiate_result")]
        [Validation(Required=false)]
        public string InitiateResult { get; set; }

    }

}
