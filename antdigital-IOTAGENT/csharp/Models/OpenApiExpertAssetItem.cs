// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 可纳入专家的资产摘要项（I-0166）
    public class OpenApiExpertAssetItem : TeaModel {
        // 资产插件ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>computer-endpoint-mcp</para>
        /// </summary>
        [NameInMap("plugin_id")]
        [Validation(Required=true)]
        public string PluginId { get; set; }

        // 资产名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>电脑操作端点</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 资产类型：SKILL/MCP
        /// <summary>
        /// <b>Example:</b>
        /// <para>MCP</para>
        /// </summary>
        [NameInMap("type")]
        [Validation(Required=true)]
        public string Type { get; set; }

        // 资产修订号
        /// <summary>
        /// <b>Example:</b>
        /// <para>3</para>
        /// </summary>
        [NameInMap("revision")]
        [Validation(Required=true)]
        public string Revision { get; set; }

    }

}
