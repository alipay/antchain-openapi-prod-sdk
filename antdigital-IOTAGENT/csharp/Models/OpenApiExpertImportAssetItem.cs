// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 导入专家包生成或复用的资产项（I-0166）
    public class OpenApiExpertImportAssetItem : TeaModel {
        // 专家包内依赖声明的 localId
        /// <summary>
        /// <b>Example:</b>
        /// <para>computer</para>
        /// </summary>
        [NameInMap("local_id")]
        [Validation(Required=true)]
        public string LocalId { get; set; }

        // 新建或复用的资产插件ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>computer-endpoint-mcp</para>
        /// </summary>
        [NameInMap("plugin_id")]
        [Validation(Required=true)]
        public string PluginId { get; set; }

        // 资产类型：SKILL/MCP
        /// <summary>
        /// <b>Example:</b>
        /// <para>MCP</para>
        /// </summary>
        [NameInMap("type")]
        [Validation(Required=true)]
        public string Type { get; set; }

        // 是否复用已有资产（false 为本次新建）
        /// <summary>
        /// <b>Example:</b>
        /// <para>false</para>
        /// </summary>
        [NameInMap("reused")]
        [Validation(Required=true)]
        public bool? Reused { get; set; }

    }

}
