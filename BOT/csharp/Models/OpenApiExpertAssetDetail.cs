// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    // 专家引用的技能或 MCP 描述（I-0166）
    public class OpenApiExpertAssetDetail : TeaModel {
        // 资产名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>英语练习助手</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 资产描述
        /// <summary>
        /// <b>Example:</b>
        /// <para>面向英语口语练习的技能</para>
        /// </summary>
        [NameInMap("description")]
        [Validation(Required=true)]
        public string Description { get; set; }

    }

}
