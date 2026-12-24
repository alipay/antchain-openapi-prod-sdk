<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UpdateBlockchainBotIotsuccessExpertRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'instanceId' => 'instance_id',
        'expertId' => 'expert_id',
        'expectedRevision' => 'expected_revision',
        'name' => 'name',
        'description' => 'description',
        'instructions' => 'instructions',
        'skillPluginIds' => 'skill_plugin_ids',
        'mcpPluginIds' => 'mcp_plugin_ids',
    ];
    public function validate() {
        Model::validateRequired('instanceId', $this->instanceId, true);
        Model::validateRequired('expertId', $this->expertId, true);
        Model::validateRequired('expectedRevision', $this->expectedRevision, true);
        Model::validateRequired('name', $this->name, true);
        Model::validateRequired('instructions', $this->instructions, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->instanceId) {
            $res['instance_id'] = $this->instanceId;
        }
        if (null !== $this->expertId) {
            $res['expert_id'] = $this->expertId;
        }
        if (null !== $this->expectedRevision) {
            $res['expected_revision'] = $this->expectedRevision;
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
        return $res;
    }
    /**
     * @param array $map
     * @return UpdateBlockchainBotIotsuccessExpertRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['instance_id'])){
            $model->instanceId = $map['instance_id'];
        }
        if(isset($map['expert_id'])){
            $model->expertId = $map['expert_id'];
        }
        if(isset($map['expected_revision'])){
            $model->expectedRevision = $map['expected_revision'];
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
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 云实例ID，认证租户内归属校验
    /**
     * @var string
     */
    public $instanceId;

    // 专家插件ID
    /**
     * @var string
     */
    public $expertId;

    // 更新时携带的乐观修订号
    /**
     * @var string
     */
    public $expectedRevision;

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

    // 已授权Skill资产引用，去重数组，允许为空
    /**
     * @var string[]
     */
    public $skillPluginIds;

    // 已授权MCP资产引用，去重数组，允许为空
    /**
     * @var string[]
     */
    public $mcpPluginIds;

}
