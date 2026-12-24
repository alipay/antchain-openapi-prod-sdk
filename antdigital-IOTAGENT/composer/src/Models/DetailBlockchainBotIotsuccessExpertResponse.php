<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class DetailBlockchainBotIotsuccessExpertResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'expertId' => 'expert_id',
        'name' => 'name',
        'description' => 'description',
        'instructions' => 'instructions',
        'skillPluginIds' => 'skill_plugin_ids',
        'mcpPluginIds' => 'mcp_plugin_ids',
        'revision' => 'revision',
        'enabled' => 'enabled',
        'availability' => 'availability',
    ];
    public function validate() {
        Model::validateRequired('expertId', $this->expertId, true);
        Model::validateRequired('name', $this->name, true);
        Model::validateRequired('description', $this->description, true);
        Model::validateRequired('instructions', $this->instructions, true);
        Model::validateRequired('skillPluginIds', $this->skillPluginIds, true);
        Model::validateRequired('mcpPluginIds', $this->mcpPluginIds, true);
        Model::validateRequired('revision', $this->revision, true);
        Model::validateRequired('enabled', $this->enabled, true);
        Model::validateRequired('availability', $this->availability, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
        }
        if (null !== $this->expertId) {
            $res['expert_id'] = $this->expertId;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->description) {
            $res['description'] = $this->description;
        }
        if (null !== $this->instructions) {
            $res['instructions'] = $this->instructions;
        }
        if (null !== $this->skillPluginIds) {
            $res['skill_plugin_ids'] = $this->skillPluginIds;
        }
        if (null !== $this->mcpPluginIds) {
            $res['mcp_plugin_ids'] = $this->mcpPluginIds;
        }
        if (null !== $this->revision) {
            $res['revision'] = $this->revision;
        }
        if (null !== $this->enabled) {
            $res['enabled'] = $this->enabled;
        }
        if (null !== $this->availability) {
            $res['availability'] = $this->availability;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return DetailBlockchainBotIotsuccessExpertResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
        }
        if(isset($map['expert_id'])){
            $model->expertId = $map['expert_id'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['description'])){
            $model->description = $map['description'];
        }
        if(isset($map['instructions'])){
            $model->instructions = $map['instructions'];
        }
        if(isset($map['skill_plugin_ids'])){
            if(!empty($map['skill_plugin_ids'])){
                $model->skillPluginIds = $map['skill_plugin_ids'];
            }
        }
        if(isset($map['mcp_plugin_ids'])){
            if(!empty($map['mcp_plugin_ids'])){
                $model->mcpPluginIds = $map['mcp_plugin_ids'];
            }
        }
        if(isset($map['revision'])){
            $model->revision = $map['revision'];
        }
        if(isset($map['enabled'])){
            $model->enabled = $map['enabled'];
        }
        if(isset($map['availability'])){
            $model->availability = $map['availability'];
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // 专家插件ID
    /**
     * @var string
     */
    public $expertId;

    // 专家名称
    /**
     * @var string
     */
    public $name;

    // 专家说明
    /**
     * @var string
     */
    public $description;

    // 本轮召唤时注入主Agent的专家指令
    /**
     * @var string
     */
    public $instructions;

    // 已授权Skill资产引用
    /**
     * @var string[]
     */
    public $skillPluginIds;

    // 已授权MCP资产引用
    /**
     * @var string[]
     */
    public $mcpPluginIds;

    // 乐观修订号，从1开始
    /**
     * @var string
     */
    public $revision;

    // 是否可召唤
    /**
     * @var bool
     */
    public $enabled;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    /**
     * @var string
     */
    public $availability;

}
