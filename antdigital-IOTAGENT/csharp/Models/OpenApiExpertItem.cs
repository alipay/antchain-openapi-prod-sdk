// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 专家摘要项（I-0166）
    public class OpenApiExpertItem : TeaModel {
        // 专家插件ID，即 ai_plugin.plugin_id，客户端按不透明字符串透传
        /// <summary>
        /// <b>Example:</b>
        /// <para>computer-use</para>
        /// </summary>
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 专家名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>电脑操作专家</para>
        /// </summary>
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 专家说明
        /// <summary>
        /// <b>Example:</b>
        /// <para>使用已授权的客户端工具检查页面</para>
        /// </summary>
        [NameInMap("description")]
        [Validation(Required=true)]
        public string Description { get; set; }

        // 乐观修订号，从1开始
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("revision")]
        [Validation(Required=true)]
        public string Revision { get; set; }

        // 是否可召唤
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("enabled")]
        [Validation(Required=true)]
        public bool? Enabled { get; set; }

        // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
        /// <summary>
        /// <b>Example:</b>
        /// <para>READY</para>
        /// </summary>
        [NameInMap("availability")]
        [Validation(Required=true)]
        public string Availability { get; set; }

    }

}
