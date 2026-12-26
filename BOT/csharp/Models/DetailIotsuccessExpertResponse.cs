// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class DetailIotsuccessExpertResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 专家插件ID
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 专家名称
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 专家说明
        [NameInMap("description")]
        [Validation(Required=true)]
        public string Description { get; set; }

        // 本轮召唤时注入主Agent的专家指令
        [NameInMap("instructions")]
        [Validation(Required=true)]
        public string Instructions { get; set; }

        // 已授权Skill资产引用
        [NameInMap("skill_plugin_ids")]
        [Validation(Required=true)]
        public List<string> SkillPluginIds { get; set; }

        // 已授权MCP资产引用
        [NameInMap("mcp_plugin_ids")]
        [Validation(Required=true)]
        public List<string> McpPluginIds { get; set; }

        // 乐观修订号，从1开始
        [NameInMap("revision")]
        [Validation(Required=true)]
        public string Revision { get; set; }

        // 是否可召唤
        [NameInMap("enabled")]
        [Validation(Required=true)]
        public bool? Enabled { get; set; }

        // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
        [NameInMap("availability")]
        [Validation(Required=true)]
        public string Availability { get; set; }

        // 已授权Skill明细（名称与描述）
        [NameInMap("skills")]
        [Validation(Required=true)]
        public List<OpenApiExpertAssetDetail> Skills { get; set; }

        // 已授权MCP明细（名称与描述）
        [NameInMap("mcps")]
        [Validation(Required=true)]
        public List<OpenApiExpertAssetDetail> Mcps { get; set; }

    }

}
